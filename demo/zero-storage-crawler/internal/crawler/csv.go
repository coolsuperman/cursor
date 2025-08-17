package crawler

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"zero-storage-crawler/internal/fileservice"
)

// generateCSV 从爬取结果生成CSV文件
func generateCSV(results []map[string]string, taskID string) (string, error) {
	if len(results) == 0 {
		return "", fmt.Errorf("没有数据可导出")
	}

	// 生成唯一文件ID
	fileID := uuid.New().String()
	
	// 创建临时目录
	tempDir := "./temp"
	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		if err := os.MkdirAll(tempDir, 0755); err != nil {
			return "", fmt.Errorf("创建临时目录失败: %w", err)
		}
	}

	// 创建CSV文件
	fileName := fmt.Sprintf("crawler_result_%s.csv", taskID)
	filePath := filepath.Join(tempDir, fileName)
	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("创建CSV文件失败: %w", err)
	}
	defer file.Close()

	// 创建CSV写入器
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 获取所有列名
	headers := make([]string, 0)
	headerSet := make(map[string]bool)

	for _, result := range results {
		for key := range result {
			if !headerSet[key] {
				headers = append(headers, key)
				headerSet[key] = true
			}
		}
	}

	// 写入表头
	if err := writer.Write(headers); err != nil {
		return "", fmt.Errorf("写入CSV表头失败: %w", err)
	}

	// 写入数据行
	for _, result := range results {
		row := make([]string, len(headers))
		for i, header := range headers {
			row[i] = result[header]
		}
		if err := writer.Write(row); err != nil {
			return "", fmt.Errorf("写入CSV数据行失败: %w", err)
		}
	}

	// 注册文件到文件服务
	expiry := time.Now().Add(15 * time.Minute)
	if err := fileservice.RegisterFile(fileID, filePath, fileName, expiry); err != nil {
		return "", fmt.Errorf("注册文件失败: %w", err)
	}

	return fileID, nil
}
