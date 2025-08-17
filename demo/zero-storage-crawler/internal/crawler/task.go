package crawler

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// 错误定义
var (
	ErrTaskNotFound = errors.New("任务不存在")
)

// TaskStatus 任务状态
type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusRunning   TaskStatus = "running"
	StatusCompleted TaskStatus = "completed"
	StatusFailed    TaskStatus = "failed"
)

// Task 爬取任务
type Task struct {
	ID        string                 `json:"id"`
	URL       string                 `json:"url"`
	Rules     map[string]interface{} `json:"rules"`
	Config    map[string]interface{} `json:"config"`
	Status    TaskStatus             `json:"status"`
	Progress  float64                `json:"progress"`
	StartTime time.Time              `json:"start_time"`
	EndTime   time.Time              `json:"end_time,omitempty"`
	Error     string                 `json:"error,omitempty"`
	FileID    string                 `json:"file_id,omitempty"`
	SessionID string                 `json:"session_id,omitempty"` // 认证会话ID
	Stats     struct {
		TotalItems   int     `json:"total_items"`
		TimeElapsed  float64 `json:"time_elapsed"`
		MemoryUsageMB float64 `json:"memory_usage_mb"`
	} `json:"stats"`
}

// 任务存储（内存中）
var (
	tasks      = make(map[string]*Task)
	tasksMutex sync.RWMutex
)

// CreateTask 创建新任务
func CreateTask(url string, rules map[string]interface{}, config map[string]interface{}) (string, error) {
	if url == "" {
		return "", errors.New("URL不能为空")
	}

	if rules == nil || len(rules) == 0 {
		return "", errors.New("爬取规则不能为空")
	}

	// 生成唯一ID
	taskID := uuid.New().String()

	// 创建任务
	task := &Task{
		ID:        taskID,
		URL:       url,
		Rules:     rules,
		Config:    config,
		Status:    StatusPending,
		Progress:  0,
		StartTime: time.Now(),
	}

	// 存储任务
	tasksMutex.Lock()
	tasks[taskID] = task
	tasksMutex.Unlock()

	return taskID, nil
}

// GetTaskStatus 获取任务状态
func GetTaskStatus(taskID string) (*Task, error) {
	tasksMutex.RLock()
	defer tasksMutex.RUnlock()

	task, exists := tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("任务 %s 不存在", taskID)
	}

	return task, nil
}

// ExecuteTask 执行爬取任务
func ExecuteTask(taskID string) {
	tasksMutex.Lock()
	task, exists := tasks[taskID]
	if !exists {
		tasksMutex.Unlock()
		return
	}

	// 更新任务状态
	task.Status = StatusRunning
	tasksMutex.Unlock()

	// 检查是否需要使用无头浏览器
	useHeadless := false
	if task.Config != nil {
		if val, ok := task.Config["use_headless"].(bool); ok && val {
			useHeadless = true
		}
	}
	
	// 检查是否是特殊网站
	if strings.Contains(task.URL, "qimai.cn") || strings.Contains(task.URL, "diandian.com") {
		useHeadless = true
	}
	
	var crawler interface{}
	var err error
	
	if useHeadless {
		// 创建无头浏览器爬取器
		crawler, err = NewHeadlessCrawler(task.URL, task.Rules, task.Config, task.SessionID)
	} else {
		// 创建普通爬取器
		crawler, err = NewCrawler(task.URL, task.Rules, task.Config, task.SessionID)
	}
	
	if err != nil {
		updateTaskStatus(taskID, StatusFailed, 0, err.Error(), "")
		return
	}

	// 执行爬取
	var results []map[string]string
	if headlessCrawler, ok := crawler.(*HeadlessCrawler); ok {
		results, err = headlessCrawler.Execute(func(progress float64) {
			updateTaskProgress(taskID, progress)
		})
	} else if normalCrawler, ok := crawler.(*Crawler); ok {
		results, err = normalCrawler.Execute(func(progress float64) {
			updateTaskProgress(taskID, progress)
		})
	} else {
		err = fmt.Errorf("不支持的爬虫类型")
	}

	if err != nil {
		updateTaskStatus(taskID, StatusFailed, 100, err.Error(), "")
		return
	}

	// 生成CSV文件
	fileID, err := generateCSV(results, taskID)
	if err != nil {
		updateTaskStatus(taskID, StatusFailed, 100, err.Error(), "")
		return
	}

			// 更新任务状态为完成
		tasksMutex.Lock()
		if task, exists = tasks[taskID]; exists {
			task.Status = StatusCompleted
			task.Progress = 100
			task.EndTime = time.Now()
			task.FileID = fileID
			task.Stats.TotalItems = len(results)
			task.Stats.TimeElapsed = time.Since(task.StartTime).Seconds()
			
			// 获取内存使用情况
			if headlessCrawler, ok := crawler.(*HeadlessCrawler); ok {
				task.Stats.MemoryUsageMB = headlessCrawler.GetMemoryUsage()
			} else if normalCrawler, ok := crawler.(*Crawler); ok {
				task.Stats.MemoryUsageMB = normalCrawler.GetMemoryUsage()
			} else {
				task.Stats.MemoryUsageMB = 0
			}
		}
		tasksMutex.Unlock()

	// 设置任务自动过期（15分钟后）
	go func(id string) {
		time.Sleep(15 * time.Minute)
		cleanupTask(id)
	}(taskID)
}

// updateTaskStatus 更新任务状态
func updateTaskStatus(taskID string, status TaskStatus, progress float64, errMsg, fileID string) {
	tasksMutex.Lock()
	defer tasksMutex.Unlock()

	task, exists := tasks[taskID]
	if !exists {
		return
	}

	task.Status = status
	task.Progress = progress
	
	if status == StatusCompleted || status == StatusFailed {
		task.EndTime = time.Now()
	}
	
	if errMsg != "" {
		task.Error = errMsg
	}
	
	if fileID != "" {
		task.FileID = fileID
	}
}

// updateTaskProgress 更新任务进度
func updateTaskProgress(taskID string, progress float64) {
	tasksMutex.Lock()
	defer tasksMutex.Unlock()

	task, exists := tasks[taskID]
	if !exists {
		return
	}

	task.Progress = progress
}

// cleanupTask 清理过期任务
func cleanupTask(taskID string) {
	tasksMutex.Lock()
	defer tasksMutex.Unlock()

	delete(tasks, taskID)
}
