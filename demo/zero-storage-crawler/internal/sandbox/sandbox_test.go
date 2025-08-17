package sandbox

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewSession(t *testing.T) {
	// 创建新会话
	session, err := NewSession()

	// 断言
	assert.NoError(t, err)
	assert.NotNil(t, session)
	assert.NotEmpty(t, session.ID)
	assert.True(t, session.IsActive)
	assert.NotZero(t, session.StartTime)
}

func TestSessionExecute(t *testing.T) {
	// 创建新会话
	session, _ := NewSession()
	defer session.Close()

	// 执行测试函数
	result, err := session.Execute(func() (interface{}, error) {
		return "测试结果", nil
	})

	// 断言
	assert.NoError(t, err)
	assert.Equal(t, "测试结果", result)

	// 检查内存使用情况
	assert.Greater(t, session.GetMemoryUsage(), 0.0)
}

func TestSessionClose(t *testing.T) {
	// 创建新会话
	session, _ := NewSession()

	// 关闭会话
	session.Close()

	// 断言
	assert.False(t, session.IsActive)
	assert.NotZero(t, session.EndTime)

	// 检查会话是否从存储中删除
	sessionsMutex.RLock()
	_, exists := sessions[session.ID]
	sessionsMutex.RUnlock()
	assert.False(t, exists)

	// 测试关闭后执行
	_, err := session.Execute(func() (interface{}, error) {
		return nil, nil
	})
	assert.Error(t, err)
}

func TestGetMemoryUsage(t *testing.T) {
	// 创建新会话
	session, _ := NewSession()
	defer session.Close()

	// 获取内存使用情况
	memUsage := session.GetMemoryUsage()

	// 断言
	assert.GreaterOrEqual(t, memUsage, 0.0)
}

func TestUpdateMemoryUsage(t *testing.T) {
	// 创建新会话
	session, _ := NewSession()
	defer session.Close()

	// 记录初始内存使用
	initialUsage := session.GetMemoryUsage()

	// 分配一些内存
	data := make([]byte, 1024*1024) // 分配1MB
	for i := range data {
		data[i] = byte(i % 256)
	}

	// 更新内存使用情况
	session.updateMemoryUsage()

	// 断言
	// 注意：这个测试可能不稳定，因为GC可能会在测试期间运行
	// 我们只是检查内存使用是否被更新了
	assert.NotEqual(t, 0.0, session.GetMemoryUsage())

	// 防止data被优化掉
	runtime.KeepAlive(data)
}

func TestGetActiveSessions(t *testing.T) {
	// 清理现有会话
	sessionsMutex.Lock()
	oldSessions := sessions
	sessions = make(map[string]*SandboxSession)
	sessionsMutex.Unlock()

	// 创建多个会话
	session1, _ := NewSession()
	session2, _ := NewSession()
	session3, _ := NewSession()

	// 获取活跃会话数量
	count := GetActiveSessions()

	// 断言
	assert.Equal(t, 3, count)

	// 关闭一个会话
	session1.Close()

	// 再次获取活跃会话数量
	count = GetActiveSessions()

	// 断言
	assert.Equal(t, 2, count)

	// 清理
	session2.Close()
	session3.Close()

	// 恢复原始会话
	sessionsMutex.Lock()
	sessions = oldSessions
	sessionsMutex.Unlock()
}

func TestCleanupInactiveSessions(t *testing.T) {
	// 清理现有会话
	sessionsMutex.Lock()
	oldSessions := sessions
	sessions = make(map[string]*SandboxSession)
	sessionsMutex.Unlock()

	// 创建多个会话
	session1, _ := NewSession()
	session2, _ := NewSession()
	session3, _ := NewSession()

	// 关闭一个会话
	session1.Close()

	// 将一个会话的开始时间设置为很久以前
	session2.StartTime = time.Now().Add(-1 * time.Hour)

	// 清理不活跃会话
	count := CleanupInactiveSessions()

	// 断言
	assert.Equal(t, 2, count) // 应该清理了2个会话
	assert.Equal(t, 1, GetActiveSessions()) // 应该只剩下1个活跃会话

	// 清理
	session3.Close()

	// 恢复原始会话
	sessionsMutex.Lock()
	sessions = oldSessions
	sessionsMutex.Unlock()
}

func TestMonitorMemory(t *testing.T) {
	// 这个测试比较复杂，因为它涉及到goroutine和定时器
	// 这里只是一个简单的示例，实际上可能需要更复杂的测试设置

	// 创建新会话
	session, _ := NewSession()
	
	// 启动内存监控
	go monitorMemory(session.ID)
	
	// 等待一段时间
	time.Sleep(100 * time.Millisecond)
	
	// 检查会话是否仍然活跃
	assert.True(t, session.IsActive)
	
	// 清理
	session.Close()
}
