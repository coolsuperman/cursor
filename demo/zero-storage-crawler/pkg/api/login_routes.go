package api

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"zero-storage-crawler/internal/login"
)

// 登录网关实例
var loginGateway *login.LoginGateway

// 初始化登录网关
func initLoginGateway(baseURL string) {
	callbackURL := baseURL + "/api/auth-callback"
	proxyDomain := baseURL
	loginGateway = login.NewLoginGateway(callbackURL, proxyDomain)
}

// registerLoginRoutes 注册登录相关路由
func registerLoginRoutes(router *gin.Engine, baseURL string) {
	// 初始化登录网关
	initLoginGateway(baseURL)

	// 登录相关API组
	loginAPI := router.Group("/api")
	{
		// 初始化登录
		loginAPI.POST("/login-init", initLoginHandler)
		
		// 登录回调
		loginAPI.POST("/auth-callback", authCallbackHandler)
		
		// 检查登录状态
		loginAPI.GET("/login-status/:id", loginStatusHandler)
	}
	
	// 登录代理页 - 注意：这个路由需要与gateway.go中生成的URL路径一致
	router.GET("/api/login-proxy", loginProxyHandler)
	
	// 登录成功页面
	router.GET("/login-success", func(c *gin.Context) {
		sessionID := c.Query("session_id")
		c.HTML(http.StatusOK, "login_success.html", gin.H{
			"title": "登录成功",
			"session_id": sessionID,
		})
	})
}

// initLoginHandler 初始化登录处理
func initLoginHandler(c *gin.Context) {
	fmt.Println("收到登录初始化请求")
	
	var request login.LoginRequest
	
	if err := c.ShouldBindJSON(&request); err != nil {
		fmt.Printf("请求参数解析失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "无效的请求参数",
		})
		return
	}
	
	fmt.Printf("登录目标URL: %s\n", request.URL)
	
	// 获取客户端IP
	clientIP := c.ClientIP()
	fmt.Printf("客户端IP: %s\n", clientIP)
	
	// 初始化登录流程
	response, err := loginGateway.InitLogin(request.URL, clientIP)
	if err != nil {
		fmt.Printf("初始化登录失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "初始化登录失败: " + err.Error(),
		})
		return
	}
	
	fmt.Printf("登录初始化成功，生成会话ID: %s\n", response.SessionID)
	fmt.Printf("登录URL: %s\n", response.LoginURL)
	
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"login_url": response.LoginURL,
		"session_id": response.SessionID,
		"expires_at": response.ExpiresAt,
	})
}

// loginProxyHandler 登录代理页处理
func loginProxyHandler(c *gin.Context) {
	// 记录请求URL
	fmt.Printf("收到登录代理请求: %s\n", c.Request.URL.String())
	
	// 获取参数
	targetURLEncoded := c.Query("target")
	sessionID := c.Query("session")
	timestamp := c.Query("timestamp")
	signature := c.Query("signature")
	callback := c.Query("callback")
	
	// 参数验证
	if targetURLEncoded == "" || sessionID == "" || timestamp == "" || signature == "" {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"message": "无效的请求参数",
		})
		return
	}
	
	// 解码目标URL
	targetURLBytes, err := base64.URLEncoding.DecodeString(targetURLEncoded)
	if err != nil {
		fmt.Printf("解码目标URL失败: %v\n", err)
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"message": "无效的目标URL编码",
		})
		return
	}
	
	targetURL := string(targetURLBytes)
	fmt.Printf("解码后的目标URL: %s\n", targetURL)
	
	// 规范化目标URL，处理嵌套的link参数
	normalizedURL, err := normalizeLoginURL(targetURL)
	if err != nil {
		fmt.Printf("规范化URL失败: %v\n", err)
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"message": "无效的目标URL格式",
		})
		return
	}
	fmt.Printf("规范化后的目标URL: %s\n", normalizedURL)
	
	// 生成登录代理页HTML
	html := loginGateway.GenerateLoginHTML(normalizedURL, sessionID, callback)
	
	// 返回HTML
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// authCallbackHandler 认证回调处理
func authCallbackHandler(c *gin.Context) {
	// 读取请求体
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "读取请求失败",
		})
		return
	}
	
	// 获取客户端IP
	clientIP := c.ClientIP()
	
	// 处理回调
	session, err := loginGateway.HandleCallback(body, clientIP)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	
	// 返回成功
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "登录成功",
		"redirect_url": "/login-success?session_id=" + session.ID,
	})
}

// normalizeLoginURL 规范化登录URL，处理嵌套的link参数
func normalizeLoginURL(inputURL string) (string, error) {
	// 解析URL
	parsedURL, err := url.Parse(inputURL)
	if err != nil {
		return "", fmt.Errorf("解析URL失败: %w", err)
	}
	
	// 获取基本URL部分（不包含查询参数）
	// baseURL := fmt.Sprintf("%s://%s%s", parsedURL.Scheme, parsedURL.Host, parsedURL.Path)
	// 注意：目前未使用baseURL变量，但保留注释以便未来可能的扩展
	
	// 解析查询参数
	queryParams := parsedURL.Query()
	
	// 如果存在link参数，递归处理
	if linkParam := queryParams.Get("link"); linkParam != "" {
		// 检查link参数是否也是一个URL
		if strings.HasPrefix(linkParam, "http://") || strings.HasPrefix(linkParam, "https://") {
			// 尝试解析link参数
			linkURL, err := url.Parse(linkParam)
			if err == nil {
				// 如果link参数是有效的URL，检查它是否指向相同的主机和路径
				if linkURL.Host == parsedURL.Host && linkURL.Path == parsedURL.Path {
					// 如果是同一个登录页面，则忽略这个link参数，避免循环
					queryParams.Del("link")
				} else {
					// 如果指向不同的页面，保留这个link参数
					// 但仍然需要规范化它
					normalizedLink, err := normalizeLoginURL(linkParam)
					if err == nil {
						queryParams.Set("link", normalizedLink)
					}
				}
			}
		}
	}
	
	// 重建URL
	parsedURL.RawQuery = queryParams.Encode()
	return parsedURL.String(), nil
}

// loginStatusHandler 检查登录状态
func loginStatusHandler(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "会话ID不能为空",
		})
		return
	}
	
	// 获取会话
	session, err := loginGateway.GetAuthSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "会话不存在或已过期",
			"logged_in": false,
		})
		return
	}
	
	// 返回会话状态
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"logged_in": true,
		"expires_at": session.ExpiresAt.Unix(),
		"remaining_seconds": int(time.Until(session.ExpiresAt).Seconds()),
	})
}
