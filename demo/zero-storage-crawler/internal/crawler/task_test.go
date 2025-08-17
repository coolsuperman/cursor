package crawler

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCreateTask(t *testing.T) {
	// 测试创建任务
	url := "https://example.com"
	rules := map[string]interface{}{
		"title": "h1",
		"content": "p",
	}
	config := map[string]interface{}{
		"max_concurrent": 5,
		"timeout": 30,
	}

	taskID, err := CreateTask(url, rules, config)

	// 断言
	assert.NoError(t, err)
	assert.NotEmpty(t, taskID)

	// 检查任务是否存在
	task, err := GetTaskStatus(taskID)
	assert.NoError(t, err)
	assert.Equal(t, url, task.URL)
	assert.Equal(t, StatusPending, task.Status)
	assert.Equal(t, 0.0, task.Progress)
	assert.NotZero(t, task.StartTime)
}

func TestCreateTaskWithEmptyURL(t *testing.T) {
	// 测试空URL
	rules := map[string]interface{}{
		"title": "h1",
	}
	
	_, err := CreateTask("", rules, nil)
	assert.Error(t, err)
}

func TestCreateTaskWithEmptyRules(t *testing.T) {
	// 测试空规则
	url := "https://example.com"
	
	_, err := CreateTask(url, nil, nil)
	assert.Error(t, err)
	
	_, err = CreateTask(url, map[string]interface{}{}, nil)
	assert.Error(t, err)
}

func TestUpdateTaskStatus(t *testing.T) {
	// 创建测试任务
	url := "https://example.com"
	rules := map[string]interface{}{"test": "test"}
	taskID, _ := CreateTask(url, rules, nil)

	// 更新状态
	updateTaskStatus(taskID, StatusRunning, 50, "", "")
	
	// 检查状态
	task, err := GetTaskStatus(taskID)
	assert.NoError(t, err)
	assert.Equal(t, StatusRunning, task.Status)
	assert.Equal(t, 50.0, task.Progress)
	
	// 更新为完成状态
	updateTaskStatus(taskID, StatusCompleted, 100, "", "file123")
	
	// 检查状态
	task, err = GetTaskStatus(taskID)
	assert.NoError(t, err)
	assert.Equal(t, StatusCompleted, task.Status)
	assert.Equal(t, 100.0, task.Progress)
	assert.Equal(t, "file123", task.FileID)
	assert.NotZero(t, task.EndTime)
}

func TestUpdateTaskProgress(t *testing.T) {
	// 创建测试任务
	url := "https://example.com"
	rules := map[string]interface{}{"test": "test"}
	taskID, _ := CreateTask(url, rules, nil)

	// 更新进度
	updateTaskProgress(taskID, 25)
	
	// 检查进度
	task, err := GetTaskStatus(taskID)
	assert.NoError(t, err)
	assert.Equal(t, 25.0, task.Progress)
	
	// 更新进度
	updateTaskProgress(taskID, 75)
	
	// 检查进度
	task, err = GetTaskStatus(taskID)
	assert.NoError(t, err)
	assert.Equal(t, 75.0, task.Progress)
}

func TestCleanupTask(t *testing.T) {
	// 创建测试任务
	url := "https://example.com"
	rules := map[string]interface{}{"test": "test"}
	taskID, _ := CreateTask(url, rules, nil)

	// 清理任务
	cleanupTask(taskID)
	
	// 检查任务是否存在
	_, err := GetTaskStatus(taskID)
	assert.Error(t, err)
}

func TestGetTaskStatusNonExistent(t *testing.T) {
	// 测试获取不存在的任务
	_, err := GetTaskStatus("non-existent-task-id")
	assert.Error(t, err)
}

// 测试任务超时自动清理
// 注意：这个测试会等待一段时间
func TestTaskAutoCleanup(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过长时间测试")
	}

	// 创建测试任务
	url := "https://example.com"
	rules := map[string]interface{}{"test": "test"}
	taskID, _ := CreateTask(url, rules, nil)

	// 更新为完成状态
	updateTaskStatus(taskID, StatusCompleted, 100, "", "")
	
	// 模拟任务自动清理（通常是15分钟，但测试中使用短时间）
	go func(id string) {
		time.Sleep(100 * time.Millisecond)
		cleanupTask(id)
	}(taskID)
	
	// 等待清理完成
	time.Sleep(200 * time.Millisecond)
	
	// 检查任务是否存在
	_, err := GetTaskStatus(taskID)
	assert.Error(t, err)
}
