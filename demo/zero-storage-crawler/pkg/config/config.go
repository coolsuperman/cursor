package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

// Config 应用配置结构
type Config struct {
	Port     string `json:"port"`
	Debug    bool   `json:"debug"`
	TempDir  string `json:"temp_dir"`
	MaxItems int    `json:"max_items"`
	Timeouts struct {
		Connect int `json:"connect"`
		Read    int `json:"read"`
		Write   int `json:"write"`
		Idle    int `json:"idle"`
	} `json:"timeouts"`
	Limits struct {
		MaxConcurrency int `json:"max_concurrency"`
		MaxMemoryMB    int `json:"max_memory_mb"`
		FileExpirySec  int `json:"file_expiry_sec"`
	} `json:"limits"`
	UserAgents []string `json:"user_agents"`
}

// 默认配置
var defaultConfig = Config{
	Port:     "8080",
	Debug:    true,
	TempDir:  "./temp",
	MaxItems: 10000,
	Timeouts: struct {
		Connect int `json:"connect"`
		Read    int `json:"read"`
		Write   int `json:"write"`
		Idle    int `json:"idle"`
	}{
		Connect: 10,
		Read:    30,
		Write:   30,
		Idle:    60,
	},
	Limits: struct {
		MaxConcurrency int `json:"max_concurrency"`
		MaxMemoryMB    int `json:"max_memory_mb"`
		FileExpirySec  int `json:"file_expiry_sec"`
	}{
		MaxConcurrency: 10,
		MaxMemoryMB:    512,
		FileExpirySec:  900, // 15分钟
	},
	UserAgents: []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/92.0.4515.107 Safari/537.36",
	},
}

// Load 加载配置
func Load() *Config {
	config := defaultConfig

	// 检查配置文件是否存在
	configPath := "./config.json"
	if _, err := os.Stat(configPath); err == nil {
		file, err := os.Open(configPath)
		if err != nil {
			log.Printf("无法打开配置文件: %v, 使用默认配置", err)
		} else {
			defer file.Close()
			decoder := json.NewDecoder(file)
			if err := decoder.Decode(&config); err != nil {
				log.Printf("解析配置文件失败: %v, 使用默认配置", err)
			}
		}
	} else {
		log.Println("配置文件不存在，使用默认配置")
		// 创建默认配置文件
		saveDefaultConfig(configPath)
	}

	// 确保临时目录存在
	ensureTempDir(config.TempDir)

	return &config
}

// 保存默认配置到文件
func saveDefaultConfig(path string) {
	data, err := json.MarshalIndent(defaultConfig, "", "  ")
	if err != nil {
		log.Printf("序列化默认配置失败: %v", err)
		return
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		log.Printf("写入默认配置失败: %v", err)
	}
}

// 确保临时目录存在
func ensureTempDir(dir string) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			log.Printf("创建临时目录失败: %v", err)
			// 回退到系统临时目录
			defaultConfig.TempDir = filepath.Join(os.TempDir(), "zero-storage-crawler")
			err = os.MkdirAll(defaultConfig.TempDir, 0755)
			if err != nil {
				log.Fatalf("无法创建临时目录: %v", err)
			}
		}
	}
}
