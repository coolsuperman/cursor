package crawler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Crawler 爬取器
type Crawler struct {
	URL           string
	Rules         map[string]interface{}
	Config        map[string]interface{}
	Client        *http.Client
	UserAgents    []string
	MaxConcurrent int
	ChunkSize     int
	Results       []map[string]string
	resultsMutex  sync.Mutex
	SessionID     string // 认证会话ID
}

// NewCrawler 创建爬取器
func NewCrawler(url string, rules map[string]interface{}, config map[string]interface{}, sessionID string) (*Crawler, error) {
	if url == "" {
		return nil, errors.New("URL不能为空")
	}

	if rules == nil || len(rules) == 0 {
		return nil, errors.New("爬取规则不能为空")
	}

	// 默认配置
	maxConcurrent := 5
	chunkSize := 1000
	timeout := 30
	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/92.0.4515.107 Safari/537.36",
	}

	// 应用自定义配置
	if config != nil {
		if val, ok := config["max_concurrent"].(float64); ok {
			maxConcurrent = int(val)
		}
		if val, ok := config["chunk_size"].(float64); ok {
			chunkSize = int(val)
		}
		if val, ok := config["timeout"].(float64); ok {
			timeout = int(val)
		}
		if val, ok := config["user_agents"].([]interface{}); ok && len(val) > 0 {
			userAgents = make([]string, len(val))
			for i, ua := range val {
				if str, ok := ua.(string); ok {
					userAgents[i] = str
				}
			}
		}
	}

	// 限制并发数
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	} else if maxConcurrent > 20 {
		maxConcurrent = 20
	}

	// 限制块大小
	if chunkSize <= 0 {
		chunkSize = 100
	} else if chunkSize > 5000 {
		chunkSize = 5000
	}

	// 创建HTTP客户端
	var client *http.Client
	var proxyURL string
	
	if sessionID != "" {
		// 如果有会话ID，创建带认证的客户端
		authClient, err := GetAuthClient(sessionID)
		if err != nil {
			return nil, fmt.Errorf("创建认证客户端失败: %w", err)
		}
		// 设置超时
		authClient.Timeout = time.Duration(timeout) * time.Second
		client = authClient
	} else {
		// 尝试创建带代理的客户端
		proxyClient, usedProxyURL, err := CreateProxyClient(url)
		if err != nil {
			fmt.Printf("创建代理客户端失败: %v，将使用普通客户端\n", err)
			client = &http.Client{
				Timeout: time.Duration(timeout) * time.Second,
			}
		} else if proxyClient != nil {
			proxyClient.Timeout = time.Duration(timeout) * time.Second
			client = proxyClient
			if usedProxyURL != "" {
				proxyURL = usedProxyURL
				fmt.Printf("使用代理: %s\n", proxyURL)
			}
		} else {
			// 创建普通客户端
			client = &http.Client{
				Timeout: time.Duration(timeout) * time.Second,
			}
		}
	}

	return &Crawler{
		URL:           url,
		Rules:         rules,
		Config:        config,
		Client:        client,
		UserAgents:    userAgents,
		MaxConcurrent: maxConcurrent,
		ChunkSize:     chunkSize,
		Results:       make([]map[string]string, 0),
		SessionID:     sessionID,
	}, nil
}

// Execute 执行爬取任务
func (c *Crawler) Execute(progressCallback func(float64)) ([]map[string]string, error) {
	// 初始化随机数生成器
	rand.Seed(time.Now().UnixNano())

	// 解析规则
	selectors, err := c.parseRules()
	if err != nil {
		return nil, err
	}

	// 获取页面内容
	doc, err := c.fetchPage(c.URL)
	if err != nil {
		return nil, err
	}

	// 计算总元素数量
	totalElements := 0
	for _, selector := range selectors {
		totalElements += doc.Find(selector).Length()
	}

	if totalElements == 0 {
		return nil, errors.New("未找到匹配的元素")
	}

	// 处理元素
	processedElements := 0
	for name, selector := range selectors {
		elements := doc.Find(selector)
		
		// 更新进度
		if progressCallback != nil {
			progress := float64(processedElements) / float64(totalElements) * 100
			progressCallback(progress)
		}

		// 处理每个元素
		elements.Each(func(i int, s *goquery.Selection) {
			// 提取数据
			data := c.extractData(name, s)
			
			// 添加到结果
			c.resultsMutex.Lock()
			c.Results = append(c.Results, data)
			c.resultsMutex.Unlock()
			
			// 更新进度
			processedElements++
			if progressCallback != nil && i%10 == 0 {
				progress := float64(processedElements) / float64(totalElements) * 100
				progressCallback(progress)
			}
		})
	}

	// 完成进度
	if progressCallback != nil {
		progressCallback(100)
	}

	return c.Results, nil
}

// parseRules 解析爬取规则
func (c *Crawler) parseRules() (map[string]string, error) {
	selectors := make(map[string]string)

	for key, value := range c.Rules {
		if selector, ok := value.(string); ok {
			selectors[key] = selector
		} else if ruleMap, ok := value.(map[string]interface{}); ok {
			if selector, ok := ruleMap["selector"].(string); ok {
				selectors[key] = selector
			}
		}
	}

	if len(selectors) == 0 {
		return nil, errors.New("未找到有效的选择器规则")
	}

	return selectors, nil
}

// fetchPage 获取页面内容
func (c *Crawler) fetchPage(targetURL string) (*goquery.Document, error) {
	// 解析URL以检查目标网站
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("解析URL失败: %w", err)
	}
	
	// 检查是否是特殊网站
	isQimaiSite := strings.Contains(parsedURL.Host, "qimai.cn")
	
	// 创建请求
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置随机User-Agent，为七麦网站使用更真实的浏览器UA
	if len(c.UserAgents) > 0 {
		userAgent := c.UserAgents[rand.Intn(len(c.UserAgents))]
		if isQimaiSite {
			// 为七麦网站使用更高级的UA
			userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36"
		}
		req.Header.Set("User-Agent", userAgent)
	}
	
	// 为特定网站添加额外的请求头
	if isQimaiSite {
		fmt.Println("检测到七麦数据网站，应用特殊处理...")
		// 添加常见浏览器请求头
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
		req.Header.Set("Cache-Control", "no-cache")
		req.Header.Set("Pragma", "no-cache")
		req.Header.Set("Sec-Ch-Ua", "\"Chromium\";v=\"134\", \"Not:A-Brand\";v=\"24\", \"Google Chrome\";v=\"134\"")
		req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
		req.Header.Set("Sec-Ch-Ua-Platform", "\"macOS\"")
		req.Header.Set("Sec-Fetch-Dest", "iframe")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Sec-Fetch-Storage-Access", "active")
		req.Header.Set("Upgrade-Insecure-Requests", "1")
		
		// 添加Referer
		req.Header.Set("Referer", "http://localhost:8080/")
		
		// 添加Cookie
		// 添加synct Cookie，这是七麦网站用于会话跟踪的Cookie
		timestamp := time.Now().Unix()
		syncCookieValue := fmt.Sprintf("%d.534", timestamp)
		cookie := &http.Cookie{
			Name:   "synct",
			Value:  syncCookieValue,
			Domain: ".qimai.cn",
			Path:   "/",
			MaxAge: 259200, // 3天
		}
		req.AddCookie(cookie)
		
		// 如果会话中有其他Cookie，也添加上
		if c.SessionID != "" {
			// 尝试从会话中获取Cookie
			sessionCookies, err := getSessionCookies(c.SessionID, "qimai.cn")
			if err == nil && len(sessionCookies) > 0 {
				for _, cookie := range sessionCookies {
					req.AddCookie(cookie)
				}
				fmt.Printf("从会话中添加了%d个Cookie\n", len(sessionCookies))
			}
		}
		
		// 添加随机延迟，避免被检测为爬虫
		delay := 1000 + rand.Intn(2000) // 1-3秒随机延迟
		fmt.Printf("为七麦网站请求添加%d毫秒延迟...\n", delay)
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	// 执行请求（带重试）
	var resp *http.Response
	var respErr error
	
	// 定义重试参数
	maxRetries := 3
	retryDelay := 2 * time.Second
	
	// 执行带重试的请求
	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, respErr = c.Client.Do(req)
		
		// 如果请求成功，跳出循环
		if respErr == nil {
			break
		}
		
		// 如果是最后一次尝试，则返回错误
		if attempt == maxRetries {
			return nil, fmt.Errorf("请求失败（已尝试%d次）: %w", maxRetries, respErr)
		}
		
		// 记录错误并准备重试
		fmt.Printf("请求失败（第%d次尝试）: %v，将在%.1f秒后重试...\n", 
			attempt, respErr, retryDelay.Seconds())
		
		// 如果是七麦网站，增加重试延迟
		if isQimaiSite {
			retryDelay = time.Duration(3+attempt*2) * time.Second
		}
		
		// 等待一段时间后重试
		time.Sleep(retryDelay)
		
		// 为下一次请求创建新的请求对象（避免重用可能已关闭的请求）
		var reqErr error
		req, reqErr = http.NewRequest("GET", targetURL, nil)
		if reqErr != nil {
			return nil, fmt.Errorf("重新创建请求失败: %w", reqErr)
		}
		
		// 重新设置请求头
		if len(c.UserAgents) > 0 {
			userAgent := c.UserAgents[rand.Intn(len(c.UserAgents))]
			if isQimaiSite {
				userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36"
			}
			req.Header.Set("User-Agent", userAgent)
		}
		
		// 如果是七麦网站，重新设置特殊请求头
		if isQimaiSite {
			req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
			req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
			req.Header.Set("Cache-Control", "no-cache")
			req.Header.Set("Pragma", "no-cache")
			req.Header.Set("Sec-Ch-Ua", "\"Chromium\";v=\"134\", \"Not:A-Brand\";v=\"24\", \"Google Chrome\";v=\"134\"")
			req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
			req.Header.Set("Sec-Ch-Ua-Platform", "\"macOS\"")
			req.Header.Set("Sec-Fetch-Dest", "iframe")
			req.Header.Set("Sec-Fetch-Mode", "navigate")
			req.Header.Set("Sec-Fetch-Site", "cross-site")
			req.Header.Set("Sec-Fetch-Storage-Access", "active")
			req.Header.Set("Upgrade-Insecure-Requests", "1")
			req.Header.Set("Referer", "http://localhost:8080/")
			
			// 更新synct Cookie值
			timestamp := time.Now().Unix()
			syncCookieValue := fmt.Sprintf("%d.534", timestamp)
			cookie := &http.Cookie{
				Name:   "synct",
				Value:  syncCookieValue,
				Domain: ".qimai.cn",
				Path:   "/",
				MaxAge: 259200,
			}
			req.AddCookie(cookie)
			
			// 重新添加会话Cookie
			if c.SessionID != "" {
				sessionCookies, cookieErr := getSessionCookies(c.SessionID, "qimai.cn")
				if cookieErr == nil && len(sessionCookies) > 0 {
					for _, cookie := range sessionCookies {
						req.AddCookie(cookie)
					}
				}
			}
		}
	}
	
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		// 对于七麦网站，提供更详细的错误信息
		if isQimaiSite {
			return nil, fmt.Errorf("七麦数据网站拒绝访问，状态码: %d，可能需要登录或验证码", resp.StatusCode)
		}
		return nil, fmt.Errorf("请求返回非200状态码: %d", resp.StatusCode)
	}

	// 读取响应体
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}
	
	// 检查是否包含反爬虫检测
	bodyStr := string(bodyBytes)
	if isQimaiSite && (strings.Contains(bodyStr, "验证码") || strings.Contains(bodyStr, "captcha") || strings.Contains(bodyStr, "请进行验证")) {
		return nil, fmt.Errorf("七麦数据网站要求验证码，需要人工干预")
	}

	// 解析HTML
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("解析HTML失败: %w", err)
	}

	return doc, nil
}

// extractData 从元素中提取数据
func (c *Crawler) extractData(name string, s *goquery.Selection) map[string]string {
	data := make(map[string]string)

	// 获取规则详情
	var extractType string
	var attr string

	if ruleMap, ok := c.Rules[name].(map[string]interface{}); ok {
		if t, ok := ruleMap["type"].(string); ok {
			extractType = t
		}
		if a, ok := ruleMap["attr"].(string); ok {
			attr = a
		}
	}

	// 根据类型提取数据
	switch extractType {
	case "text":
		data[name] = s.Text()
	case "html":
		html, _ := s.Html()
		data[name] = html
	case "attr":
		if attr != "" {
			val, exists := s.Attr(attr)
			if exists {
				data[name] = val
			}
		}
	default:
		// 默认提取文本
		data[name] = s.Text()
	}

	return data
}

// GetMemoryUsage 获取内存使用情况
func (c *Crawler) GetMemoryUsage() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.Alloc) / 1024 / 1024 // 转换为MB
}
