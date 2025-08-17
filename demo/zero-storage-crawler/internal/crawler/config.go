package crawler

import (
	"encoding/json"
	"fmt"
	"os"
)

// CrawlerConfig 爬虫配置
type CrawlerConfig struct {
	// 基本配置
	MaxConcurrent int    `json:"max_concurrent"`
	ChunkSize     int    `json:"chunk_size"`
	Timeout       int    `json:"timeout"`
	
	// 无头浏览器配置
	UseHeadless   bool   `json:"use_headless"`
	ChromePath    string `json:"chrome_path"`
	UserAgent     string `json:"user_agent"`
	
	// 代理配置
	UseProxy      bool   `json:"use_proxy"`
	ProxyURL      string `json:"proxy_url"`
	
	// 反爬虫配置
	RandomDelay   bool   `json:"random_delay"`
	MinDelay      int    `json:"min_delay"`
	MaxDelay      int    `json:"max_delay"`
	
	// 重试配置
	MaxRetries    int    `json:"max_retries"`
	RetryDelay    int    `json:"retry_delay"`
}

// DefaultConfig 默认配置
func DefaultConfig() *CrawlerConfig {
	return &CrawlerConfig{
		MaxConcurrent: 5,
		ChunkSize:     1000,
		Timeout:       30,
		UseHeadless:   false,
		ChromePath:    "",
		UserAgent:     "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
		UseProxy:      false,
		ProxyURL:      "",
		RandomDelay:   true,
		MinDelay:      1000,
		MaxDelay:      3000,
		MaxRetries:    3,
		RetryDelay:    2,
	}
}

// LoadConfig 从文件加载配置
func LoadConfig(configPath string) (*CrawlerConfig, error) {
	// 如果配置文件不存在，返回默认配置
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}
	
	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	
	// 解析JSON
	config := DefaultConfig()
	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	
	return config, nil
}

// SaveConfig 保存配置到文件
func SaveConfig(config *CrawlerConfig, configPath string) error {
	// 序列化为JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	
	// 写入文件
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}
	
	return nil
}

// GetConfigForURL 根据URL获取特定配置
func GetConfigForURL(url string, baseConfig *CrawlerConfig) *CrawlerConfig {
	config := *baseConfig // 复制基础配置
	
	// 为特殊网站启用无头浏览器
	if contains(url, "qimai.cn") || contains(url, "diandian.com") {
		config.UseHeadless = true
		config.RandomDelay = true
		config.MinDelay = 2000
		config.MaxDelay = 5000
		config.MaxRetries = 5
		config.RetryDelay = 3
	}
	
	return &config
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || 
		s[len(s)-len(substr):] == substr || 
		containsSubstring(s, substr))))
}

// containsSubstring 检查字符串中间是否包含子字符串
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
