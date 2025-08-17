package login

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// 安全密钥（在实际应用中应从配置中读取）
var secretKey = []byte("crawler-login-secret-key-2025")

// LoginGateway 登录网关
type LoginGateway struct {
	sessionManager *SessionManager
	callbackURL    string
	proxyDomain    string
}

// LoginRequest 登录请求
type LoginRequest struct {
	URL string `json:"url" binding:"required,url"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	LoginURL  string `json:"login_url"`
	SessionID string `json:"session_id"`
	ExpiresAt int64  `json:"expires_at"`
}

// AuthCallback 认证回调
type AuthCallback struct {
	SessionID string              `json:"session_id"`
	Cookies   []*http.Cookie      `json:"cookies"`
	Tokens    map[string]string   `json:"tokens"`
	Success   bool                `json:"success"`
	Message   string              `json:"message"`
}

// NewLoginGateway 创建登录网关
func NewLoginGateway(callbackURL, proxyDomain string) *LoginGateway {
	return &LoginGateway{
		sessionManager: NewSessionManager(),
		callbackURL:    callbackURL,
		proxyDomain:    proxyDomain,
	}
}

// InitLogin 初始化登录流程
func (lg *LoginGateway) InitLogin(targetURL, sourceIP string) (*LoginResponse, error) {
	// 验证URL
	_, err := url.Parse(targetURL)
	if err != nil {
		return nil, errors.New("无效的URL")
	}

	// 创建会话
	session := lg.sessionManager.CreateSession(sourceIP)

	// 生成登录代理URL
	loginURL, err := lg.generateLoginURL(targetURL, session.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		LoginURL:  loginURL,
		SessionID: session.ID,
		ExpiresAt: session.ExpiresAt.Unix(),
	}, nil
}

// generateLoginURL 生成登录代理URL
func (lg *LoginGateway) generateLoginURL(targetURL, sessionID string) (string, error) {
	// 创建签名
	timestamp := time.Now().Unix()
	payload := fmt.Sprintf("%s|%s|%d", sessionID, targetURL, timestamp)
	signature := lg.generateSignature(payload)

	// 构建代理URL
	params := url.Values{}
	params.Add("target", base64.URLEncoding.EncodeToString([]byte(targetURL)))
	params.Add("session", sessionID)
	params.Add("timestamp", fmt.Sprintf("%d", timestamp))
	params.Add("signature", signature)
	params.Add("callback", lg.callbackURL)

	generatedURL := fmt.Sprintf("%s/api/login-proxy?%s", lg.proxyDomain, params.Encode())
	fmt.Printf("生成的登录代理URL: %s\n", generatedURL)
	return generatedURL, nil
}

// generateSignature 生成签名
func (lg *LoginGateway) generateSignature(payload string) string {
	h := hmac.New(sha256.New, secretKey)
	h.Write([]byte(payload))
	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}

// verifySignature 验证签名
func (lg *LoginGateway) verifySignature(payload, signature string) bool {
	expectedSignature := lg.generateSignature(payload)
	return hmac.Equal(
		[]byte(signature),
		[]byte(expectedSignature),
	)
}

// HandleCallback 处理认证回调
func (lg *LoginGateway) HandleCallback(data []byte, sourceIP string) (*AuthSession, error) {
	var callback AuthCallback
	if err := json.Unmarshal(data, &callback); err != nil {
		return nil, errors.New("无效的回调数据")
	}

	if !callback.Success {
		return nil, errors.New("登录失败: " + callback.Message)
	}

	// 获取会话
	session, err := lg.sessionManager.GetSession(callback.SessionID)
	if err != nil {
		return nil, err
	}

	// 验证来源IP
	if session.SourceIP != sourceIP {
		return nil, errors.New("IP地址不匹配，可能存在安全风险")
	}

	// 更新会话凭证
	err = lg.sessionManager.UpdateSession(callback.SessionID, callback.Cookies, callback.Tokens)
	if err != nil {
		return nil, err
	}

	return session, nil
}

// GetAuthSession 获取认证会话
func (lg *LoginGateway) GetAuthSession(sessionID string) (*AuthSession, error) {
	return lg.sessionManager.GetSession(sessionID)
}

// GenerateLoginHTML 生成登录代理页HTML
func (lg *LoginGateway) GenerateLoginHTML(targetURL, sessionID, callbackURL string) string {
	fmt.Printf("生成登录代理页HTML，目标URL: %s, 会话ID: %s\n", targetURL, sessionID)
	
	// 解析URL以获取主机和路径信息
	parsedURL, err := url.Parse(targetURL)
	if err == nil {
		fmt.Printf("目标URL的主机: %s, 路径: %s\n", parsedURL.Host, parsedURL.Path)
		
		// 检查是否是特殊网站的登录页面
		if parsedURL.Host == "app.diandian.com" && strings.Contains(parsedURL.Path, "login") {
			fmt.Println("检测到点点网站登录页面，启用特殊处理")
		} else if strings.Contains(parsedURL.Host, "qimai.cn") {
			fmt.Println("检测到七麦数据网站，启用特殊处理")
		}
	}
	// 简单的HTML模板，实际应用中应使用模板引擎
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>安全登录代理</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; padding: 0; background-color: #f5f5f5; }
        .container { max-width: 800px; margin: 50px auto; padding: 20px; background-color: white; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .header { text-align: center; padding-bottom: 20px; border-bottom: 1px solid #eee; margin-bottom: 20px; }
        .content { margin: 20px 0; }
        .footer { text-align: center; margin-top: 30px; font-size: 12px; color: #666; }
        iframe { width: 100%%; height: 500px; border: 1px solid #ddd; }
        .warning { background-color: #fff8e1; padding: 10px; border-left: 4px solid #ffc107; margin: 20px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h2>零存储爬虫服务 - 安全登录</h2>
            <p>请在下方完成登录，登录成功后将自动返回</p>
        </div>
        
        <div class="warning">
            <p><strong>安全提示:</strong> 您的登录凭证将仅在内存中临时保存，不会被持久化存储。会话将在30分钟后自动过期。</p>
        </div>
        
        <div class="content">
            <iframe id="loginFrame" src="%s"></iframe>
        </div>
        
        <div class="footer">
            <p>登录成功后将自动处理，请勿关闭此页面</p>
        </div>
    </div>

    <script>
        // 拦截XHR请求以捕获API调用
        (function(open) {
            XMLHttpRequest.prototype.open = function() {
                this.addEventListener("readystatechange", function() {
                    if (this.readyState === 4) {
                        try {
                            // 记录API请求
                            console.log('API请求:', arguments[1], this.status);
                            
                            // 检查是否是登录相关API
                            if (this.responseURL && (
                                this.responseURL.includes('/login') || 
                                this.responseURL.includes('/user/login') ||
                                this.responseURL.includes('/auth') ||
                                this.responseURL.includes('/qimai') ||
                                this.responseURL.includes('/account')
                            )) {
                                console.log('检测到登录API调用:', this.responseURL);
                                
                                // 收集请求头和响应
                                const headers = {};
                                this.getAllResponseHeaders().trim().split(/[\r\n]+/).forEach(line => {
                                    const parts = line.split(': ');
                                    const header = parts.shift();
                                    const value = parts.join(': ');
                                    headers[header] = value;
                                });
                                
                                // 收集认证信息
                                const authData = {
                                    url: this.responseURL,
                                    status: this.status,
                                    headers: headers,
                                    response: this.responseText
                                };
                                
                                // 通知登录成功
                                window.postMessage({
                                    type: 'login_success',
                                    tokens: {
                                        'api_auth': JSON.stringify(authData)
                                    }
                                }, window.location.origin);
                            }
                        } catch (e) {
                            console.error('API监控错误:', e);
                        }
                    }
                }, false);
                open.apply(this, arguments);
            };
        })(XMLHttpRequest.prototype.open);
        
        // 监听登录完成消息
        window.addEventListener('message', function(event) {
            // 验证来源
            if (new URL(event.origin).hostname === window.location.hostname) {
                if (event.data && event.data.type === 'login_success') {
                    // 收集cookies
                    const cookies = document.cookie.split(';').map(cookie => {
                        const parts = cookie.trim().split('=');
                        return {
                            name: parts[0],
                            value: parts.slice(1).join('=')
                        };
                    });
                    
                    // 收集localStorage中可能的token
                    const localStorageTokens = {};
                    try {
                        for (let i = 0; i < localStorage.length; i++) {
                            const key = localStorage.key(i);
                            if (key && (key.includes('token') || key.includes('auth') || key.includes('session'))) {
                                localStorageTokens[key] = localStorage.getItem(key);
                            }
                        }
                    } catch (e) {
                        console.error('无法访问localStorage:', e);
                    }
                    
                    // 合并tokens
                    const tokens = {
                        ...event.data.tokens || {},
                        ...localStorageTokens
                    };
                    
                    // 发送到回调
                    fetch('%s', {
                        method: 'POST',
                        headers: {
                            'Content-Type': 'application/json'
                        },
                        body: JSON.stringify({
                            session_id: '%s',
                            cookies: cookies,
                            tokens: tokens,
                            success: true
                        }),
                        credentials: 'include'
                    })
                    .then(response => response.json())
                    .then(data => {
                        if (data.success) {
                            window.location.href = data.redirect_url;
                        } else {
                            alert('登录处理失败: ' + data.message);
                        }
                    })
                    .catch(error => {
                        console.error('Error:', error);
                        alert('登录处理出错，请重试');
                    });
                }
            }
        });
        
        // 监听iframe内的登录完成
        function checkLoginStatus() {
            try {
                const frame = document.getElementById('loginFrame');
                if (frame.contentWindow.location.href !== '%s') {
                    // 登录可能已完成，发送消息
                    window.postMessage({
                        type: 'login_success',
                        tokens: {}
                    }, window.location.origin);
                }
            } catch (e) {
                // 可能是跨域错误，忽略
            }
            setTimeout(checkLoginStatus, 2000);
        }
        
        setTimeout(checkLoginStatus, 5000);
    </script>
</body>
</html>
`, targetURL, callbackURL, sessionID, targetURL)
}
