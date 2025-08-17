package fileservice

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

// FileInfo 文件信息
type FileInfo struct {
	ID       string    `json:"id"`
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Created  time.Time `json:"created"`
	Expiry   time.Time `json:"expiry"`
	Downloaded bool     `json:"downloaded"`
}

// 文件存储（内存中）
var (
	files      = make(map[string]FileInfo)
	filesMutex sync.RWMutex
)

// RegisterFile 注册文件
func RegisterFile(id, path, name string, expiry time.Time) error {
	if id == "" || path == "" || name == "" {
		return errors.New("文件ID、路径和名称不能为空")
	}

	// 获取文件信息
	fileInfo, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 创建文件记录
	file := FileInfo{
		ID:       id,
		Path:     path,
		Name:     name,
		Size:     fileInfo.Size(),
		Created:  time.Now(),
		Expiry:   expiry,
		Downloaded: false,
	}

	// 存储文件记录
	filesMutex.Lock()
	files[id] = file
	filesMutex.Unlock()

	// 设置文件过期清理
	go func(fileID string, filePath string, expiryTime time.Time) {
		time.Sleep(time.Until(expiryTime))
		CleanupFile(fileID)
	}(id, path, expiry)

	return nil
}

// GetFile 获取文件信息
func GetFile(id string) (string, string, error) {
	filesMutex.RLock()
	defer filesMutex.RUnlock()

	file, exists := files[id]
	if !exists {
		return "", "", fmt.Errorf("文件 %s 不存在", id)
	}

	// 检查文件是否过期
	if time.Now().After(file.Expiry) {
		return "", "", errors.New("文件已过期")
	}

	// 检查文件是否存在
	if _, err := os.Stat(file.Path); os.IsNotExist(err) {
		return "", "", errors.New("文件不存在")
	}

	// 更新下载状态
	file.Downloaded = true
	files[id] = file

	return file.Path, file.Name, nil
}

// CleanupFile 清理文件
func CleanupFile(id string) {
	filesMutex.Lock()
	defer filesMutex.Unlock()

	file, exists := files[id]
	if !exists {
		return
	}

	// 删除文件
	os.Remove(file.Path)

	// 删除记录
	delete(files, id)
}

// ListFiles 列出所有文件（用于管理）
func ListFiles() []FileInfo {
	filesMutex.RLock()
	defer filesMutex.RUnlock()

	result := make([]FileInfo, 0, len(files))
	for _, file := range files {
		result = append(result, file)
	}

	return result
}

// CleanupExpiredFiles 清理所有过期文件
func CleanupExpiredFiles() int {
	filesMutex.Lock()
	defer filesMutex.Unlock()

	now := time.Now()
	count := 0

	for id, file := range files {
		if now.After(file.Expiry) {
			// 删除文件
			os.Remove(file.Path)

			// 删除记录
			delete(files, id)
			count++
		}
	}

	return count
}

// 初始化文件清理任务
func init() {
	// 每小时清理一次过期文件
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			CleanupExpiredFiles()
		}
	}()
}
