package crawler

import (
	"fmt"
	"net/http"
	"strings"
	"zero-storage-crawler/internal/login"
)

// GetAuthClient 获取带认证的HTTP客户端
func GetAuthClient(sessionID string) (*http.Client, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}

	// 创建认证注入器
	injector := login.NewAuthInjector()
	
	// 创建带认证的HTTP客户端
	client := injector.CreateAuthClient(sessionID)
	
	return client, nil
}

// getSessionCookies 从会话中获取特定域名的Cookie
func getSessionCookies(sessionID, domain string) ([]*http.Cookie, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}

	// 创建会话管理器
	sessionManager := login.NewSessionManager()
	
	// 获取会话
	session, err := sessionManager.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("获取会话失败: %w", err)
	}
	
	// 过滤出特定域名的Cookie
	var cookies []*http.Cookie
	for _, cookie := range session.Cookies {
		// 检查Cookie域名是否匹配
		if cookie.Domain == domain || 
		   strings.HasSuffix(cookie.Domain, "."+domain) || 
		   strings.HasSuffix(domain, cookie.Domain) {
			cookies = append(cookies, cookie)
		}
	}
	
	return cookies, nil
}

// SetTaskSessionID 设置任务的会话ID
func SetTaskSessionID(taskID, sessionID string) error {
	tasksMutex.Lock()
	defer tasksMutex.Unlock()

	task, exists := tasks[taskID]
	if !exists {
		return ErrTaskNotFound
	}

	task.SessionID = sessionID
	return nil
}