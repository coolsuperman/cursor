package crawler

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// ProxyManager 代理管理器
type ProxyManager struct {
	proxies     []string
	currentIdx  int
	mutex       sync.Mutex
	proxyStatus map[string]bool // true表示可用，false表示不可用
}

var (
	proxyManager     *ProxyManager
	proxyManagerOnce sync.Once
)

// GetProxyManager 获取代理管理器单例
func GetProxyManager() *ProxyManager {
	proxyManagerOnce.Do(func() {
		proxyManager = &ProxyManager{
			proxies: []string{
				// 这里可以添加代理服务器地址，例如：
				// "http://127.0.0.1:7890",  // 本地代理
				// "http://proxy.example.com:8080",
				// "socks5://127.0.0.1:1080",
			},
			currentIdx:  0,
			proxyStatus: make(map[string]bool),
		}
		
		// 初始化所有代理状态为可用
		for _, proxy := range proxyManager.proxies {
			proxyManager.proxyStatus[proxy] = true
		}
	})
	
	return proxyManager
}

// AddProxy 添加代理
func (pm *ProxyManager) AddProxy(proxyURL string) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	
	// 检查代理是否已存在
	for _, p := range pm.proxies {
		if p == proxyURL {
			return
		}
	}
	
	pm.proxies = append(pm.proxies, proxyURL)
	pm.proxyStatus[proxyURL] = true
}

// GetNextProxy 获取下一个可用代理
func (pm *ProxyManager) GetNextProxy() string {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	
	if len(pm.proxies) == 0 {
		return ""
	}
	
	// 尝试找到一个可用的代理
	startIdx := pm.currentIdx
	for i := 0; i < len(pm.proxies); i++ {
		idx := (startIdx + i) % len(pm.proxies)
		proxy := pm.proxies[idx]
		
		if pm.proxyStatus[proxy] {
			pm.currentIdx = (idx + 1) % len(pm.proxies)
			return proxy
		}
	}
	
	// 如果所有代理都不可用，重置所有代理状态为可用，并返回第一个
	for _, proxy := range pm.proxies {
		pm.proxyStatus[proxy] = true
	}
	
	if len(pm.proxies) > 0 {
		pm.currentIdx = 1
		return pm.proxies[0]
	}
	
	return ""
}

// MarkProxyStatus 标记代理状态
func (pm *ProxyManager) MarkProxyStatus(proxyURL string, available bool) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	
	pm.proxyStatus[proxyURL] = available
}

// CreateProxyClient 创建带代理的HTTP客户端
func CreateProxyClient(targetURL string) (*http.Client, string, error) {
	// 获取代理管理器
	pm := GetProxyManager()
	
	// 检查是否需要使用代理
	needProxy := false
	parsedURL, err := url.Parse(targetURL)
	if err == nil {
		// 对于特定网站使用代理
		if strings.Contains(parsedURL.Host, "qimai.cn") {
			needProxy = true
		}
	}
	
	// 如果不需要代理，返回普通客户端
	if !needProxy {
		return &http.Client{}, "", nil
	}
	
	// 获取下一个可用代理
	proxyURL := pm.GetNextProxy()
	if proxyURL == "" {
		// 如果没有可用代理，返回普通客户端
		return &http.Client{}, "", nil
	}
	
	// 解析代理URL
	proxy, err := url.Parse(proxyURL)
	if err != nil {
		return nil, "", fmt.Errorf("解析代理URL失败: %w", err)
	}
	
	// 创建带代理的传输层
	transport := &http.Transport{
		Proxy: http.ProxyURL(proxy),
	}
	
	// 创建客户端
	client := &http.Client{
		Transport: transport,
	}
	
	return client, proxyURL, nil
}
