package login

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// AuthInjector 鉴权注入引擎
type AuthInjector struct {
	sessionManager *SessionManager
}

// NewAuthInjector 创建鉴权注入引擎
func NewAuthInjector() *AuthInjector {
	return &AuthInjector{
		sessionManager: NewSessionManager(),
	}
}

// InjectAuth 注入认证信息到请求
func (ai *AuthInjector) InjectAuth(req *http.Request, sessionID string) error {
	// 获取会话
	session, err := ai.sessionManager.GetSession(sessionID)
	if err != nil {
		return err
	}

	// 注入Cookies
	if len(session.Cookies) > 0 {
		for _, cookie := range session.Cookies {
			// 检查cookie是否适用于当前请求
			if ai.isCookieApplicable(cookie, req.URL) {
				req.AddCookie(cookie)
			}
		}
	}

	// 注入Authorization头
	if token, exists := session.Tokens["authorization"]; exists {
		req.Header.Set("Authorization", token)
	}

	// 注入Bearer Token
	if token, exists := session.Tokens["bearer"]; exists {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// 注入其他自定义Token
	for key, value := range session.Tokens {
		if key != "authorization" && key != "bearer" {
			if key == "api_auth" {
				// 处理API认证信息
				ai.injectAPIAuth(req, value)
			} else {
				req.Header.Set("X-Auth-"+strings.ToUpper(key[:1])+key[1:], value)
			}
		}
	}

	return nil
}

// injectAPIAuth 注入API认证信息
func (ai *AuthInjector) injectAPIAuth(req *http.Request, authDataJSON string) {
	// 尝试解析API认证信息
	var authData map[string]interface{}
	err := json.Unmarshal([]byte(authDataJSON), &authData)
	if err != nil {
		fmt.Printf("解析API认证信息失败: %v\n", err)
		return
	}
	
	// 检查是否是特殊网站的API请求
	apiURL, ok := authData["url"].(string)
	if ok {
		if strings.Contains(apiURL, "api.diandian.com") {
			fmt.Println("检测到点点网站API认证信息，应用特殊处理")
			
			// 添加常见的点点网站API请求头
			req.Header.Set("Origin", "https://app.diandian.com")
			req.Header.Set("Referer", "https://app.diandian.com/")
			req.Header.Set("Platform", "3") // Web平台
			req.Header.Set("Language", "zh")
		} else if strings.Contains(apiURL, "qimai.cn") {
			fmt.Println("检测到七麦数据网站API认证信息，应用特殊处理")
			
			// 添加常见的七麦网站API请求头
			req.Header.Set("Origin", "https://www.qimai.cn")
			req.Header.Set("Referer", "https://www.qimai.cn/")
			req.Header.Set("Accept", "application/json, text/plain, */*")
			req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
			req.Header.Set("Content-Type", "application/json;charset=UTF-8")
			req.Header.Set("Sec-Ch-Ua", "\"Chromium\";v=\"134\", \"Not:A-Brand\";v=\"24\", \"Google Chrome\";v=\"134\"")
			req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
			req.Header.Set("Sec-Ch-Ua-Platform", "\"macOS\"")
			req.Header.Set("Sec-Fetch-Dest", "empty")
			req.Header.Set("Sec-Fetch-Mode", "cors")
			req.Header.Set("Sec-Fetch-Site", "same-site")
			
			// 七麦网站需要特殊的分析和处理
			fmt.Println("注意：七麦数据网站可能需要额外的加密参数处理")
		}
		
		// 如果有响应头信息，提取可能的认证信息
		if headers, ok := authData["headers"].(map[string]interface{}); ok {
			for key, value := range headers {
				if strValue, ok := value.(string); ok {
					// 只复制特定的头信息
					lcKey := strings.ToLower(key)
					if strings.Contains(lcKey, "auth") || 
					   strings.Contains(lcKey, "token") || 
					   strings.Contains(lcKey, "cookie") ||
					   strings.Contains(lcKey, "session") {
						req.Header.Set(key, strValue)
					}
				}
			}
		}
	}
}

// isCookieApplicable 检查Cookie是否适用于当前请求
func (ai *AuthInjector) isCookieApplicable(cookie *http.Cookie, requestURL *url.URL) bool {
	// 如果Cookie没有指定域名，或者域名为空，则适用于所有请求
	if cookie.Domain == "" {
		return true
	}

	// 检查域名是否匹配
	requestDomain := requestURL.Hostname()
	cookieDomain := cookie.Domain

	// 如果Cookie域名以.开头，移除
	if strings.HasPrefix(cookieDomain, ".") {
		cookieDomain = cookieDomain[1:]
	}

	// 检查请求域名是否以Cookie域名结尾
	return strings.HasSuffix(requestDomain, cookieDomain)
}

// CreateAuthClient 创建带认证的HTTP客户端
func (ai *AuthInjector) CreateAuthClient(sessionID string) *http.Client {
	return &http.Client{
		Transport: &AuthTransport{
			Base:      http.DefaultTransport,
			SessionID: sessionID,
			Injector:  ai,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// 允许最多10次重定向
			if len(via) >= 10 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}

// AuthTransport 认证传输层
type AuthTransport struct {
	Base      http.RoundTripper
	SessionID string
	Injector  *AuthInjector
}

// RoundTrip 实现http.RoundTripper接口
func (t *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// 克隆请求，避免修改原始请求
	reqCopy := req.Clone(req.Context())
	
	// 注入认证信息
	if err := t.Injector.InjectAuth(reqCopy, t.SessionID); err != nil {
		return nil, err
	}
	
	// 使用基础传输层发送请求
	return t.Base.RoundTrip(reqCopy)
}
