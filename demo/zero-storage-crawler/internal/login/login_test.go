package login

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSessionManager(t *testing.T) {
	// 创建会话管理器
	manager := NewSessionManager()
	
	// 测试创建会话
	session := manager.CreateSession("127.0.0.1")
	assert.NotNil(t, session)
	assert.NotEmpty(t, session.ID)
	assert.Equal(t, "127.0.0.1", session.SourceIP)
	assert.True(t, session.ExpiresAt.After(time.Now()))
	
	// 测试获取会话
	retrievedSession, err := manager.GetSession(session.ID)
	assert.NoError(t, err)
	assert.Equal(t, session.ID, retrievedSession.ID)
	
	// 测试更新会话
	cookies := []*http.Cookie{
		{Name: "test", Value: "value", Domain: "example.com"},
	}
	tokens := map[string]string{
		"authorization": "Bearer token123",
	}
	
	err = manager.UpdateSession(session.ID, cookies, tokens)
	assert.NoError(t, err)
	
	// 验证更新
	updatedSession, _ := manager.GetSession(session.ID)
	assert.Equal(t, 1, len(updatedSession.Cookies))
	assert.Equal(t, "test", updatedSession.Cookies[0].Name)
	assert.Equal(t, "Bearer token123", updatedSession.Tokens["authorization"])
	
	// 测试删除会话
	manager.DeleteSession(session.ID)
	_, err = manager.GetSession(session.ID)
	assert.Error(t, err)
}

func TestLoginGateway(t *testing.T) {
	// 创建登录网关
	gateway := NewLoginGateway("http://example.com/callback", "http://example.com")
	
	// 测试初始化登录
	response, err := gateway.InitLogin("http://target.com/login", "127.0.0.1")
	assert.NoError(t, err)
	assert.NotEmpty(t, response.SessionID)
	assert.NotEmpty(t, response.LoginURL)
	assert.True(t, response.ExpiresAt > time.Now().Unix())
	
	// 测试处理回调
	callbackData := AuthCallback{
		SessionID: response.SessionID,
		Cookies: []*http.Cookie{
			{Name: "test", Value: "value"},
		},
		Tokens: map[string]string{
			"authorization": "Bearer token123",
		},
		Success: true,
	}
	
	jsonData, _ := json.Marshal(callbackData)
	session, err := gateway.HandleCallback(jsonData, "127.0.0.1")
	assert.NoError(t, err)
	assert.Equal(t, response.SessionID, session.ID)
	assert.Equal(t, 1, len(session.Cookies))
	
	// 测试IP不匹配
	_, err = gateway.HandleCallback(jsonData, "192.168.1.1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "IP地址不匹配")
}

func TestAuthInjector(t *testing.T) {
	// 创建会话管理器和认证注入器
	manager := NewSessionManager()
	injector := NewAuthInjector()
	
	// 创建会话
	session := manager.CreateSession("127.0.0.1")
	
	// 添加认证信息
	cookies := []*http.Cookie{
		{Name: "session", Value: "abc123", Domain: "example.com"},
		{Name: "user", Value: "testuser", Domain: "example.com"},
	}
	tokens := map[string]string{
		"authorization": "Bearer token123",
		"api_key": "key456",
	}
	
	err := manager.UpdateSession(session.ID, cookies, tokens)
	assert.NoError(t, err)
	
	// 创建测试请求
	req := httptest.NewRequest("GET", "https://example.com/api", nil)
	
	// 注入认证信息
	err = injector.InjectAuth(req, session.ID)
	assert.NoError(t, err)
	
	// 验证Cookie是否被注入
	requestCookies := req.Cookies()
	assert.Equal(t, 2, len(requestCookies))
	
	// 验证Header是否被注入
	assert.Equal(t, "Bearer token123", req.Header.Get("Authorization"))
	assert.Equal(t, "key456", req.Header.Get("X-Auth-Api_key"))
	
	// 测试创建认证客户端
	client := injector.CreateAuthClient(session.ID)
	assert.NotNil(t, client)
	
	// 测试无效会话ID
	err = injector.InjectAuth(req, "invalid-id")
	assert.Error(t, err)
}

func TestGenerateLoginHTML(t *testing.T) {
	gateway := NewLoginGateway("http://example.com/callback", "http://example.com")
	html := gateway.GenerateLoginHTML("http://target.com/login", "session123", "http://example.com/callback")
	
	// 验证HTML包含必要的元素
	assert.Contains(t, html, "安全登录代理")
	assert.Contains(t, html, "session123")
	assert.Contains(t, html, "http://target.com/login")
	assert.Contains(t, html, "http://example.com/callback")
}
