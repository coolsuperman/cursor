package sandbox

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// MemoryThreshold 内存阈值（MB）
const MemoryThreshold = 512

// SandboxSession 沙箱会话
type SandboxSession struct {
	ID          string
	StartTime   time.Time
	EndTime     time.Time
	IsActive    bool
	MemoryUsage float64
	mutex       sync.Mutex
}

// 会话存储
var (
	sessions      = make(map[string]*SandboxSession)
	sessionsMutex sync.RWMutex
)

// NewSession 创建新的沙箱会话
func NewSession() (*SandboxSession, error) {
	// 检查当前内存使用情况
	if getCurrentMemoryUsage() > MemoryThreshold {
		return nil, errors.New("系统内存不足，无法创建新会话")
	}

	session := &SandboxSession{
		ID:        fmt.Sprintf("session_%d", time.Now().UnixNano()),
		StartTime: time.Now(),
		IsActive:  true,
	}

	// 存储会话
	sessionsMutex.Lock()
	sessions[session.ID] = session
	sessionsMutex.Unlock()

	// 启动内存监控
	go monitorMemory(session.ID)

	return session, nil
}

// Execute 在沙箱中执行函数
func (s *SandboxSession) Execute(fn func() (interface{}, error)) (interface{}, error) {
	s.mutex.Lock()
	if !s.IsActive {
		s.mutex.Unlock()
		return nil, errors.New("会话已关闭")
	}
	s.mutex.Unlock()

	// 执行前检查内存
	if getCurrentMemoryUsage() > MemoryThreshold {
		s.Close()
		return nil, errors.New("内存使用超过阈值，操作已取消")
	}

	// 执行函数
	result, err := fn()

	// 执行后更新内存使用情况
	s.updateMemoryUsage()

	return result, err
}

// Close 关闭会话
func (s *SandboxSession) Close() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.IsActive {
		return
	}

	s.IsActive = false
	s.EndTime = time.Now()

	// 从存储中删除
	sessionsMutex.Lock()
	delete(sessions, s.ID)
	sessionsMutex.Unlock()

	// 强制垃圾回收
	runtime.GC()
}

// GetMemoryUsage 获取会话内存使用情况
func (s *SandboxSession) GetMemoryUsage() float64 {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.MemoryUsage
}

// updateMemoryUsage 更新内存使用情况
func (s *SandboxSession) updateMemoryUsage() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.MemoryUsage = getCurrentMemoryUsage()
}

// getCurrentMemoryUsage 获取当前内存使用情况
func getCurrentMemoryUsage() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.Alloc) / 1024 / 1024 // 转换为MB
}

// monitorMemory 监控内存使用情况
func monitorMemory(sessionID string) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		sessionsMutex.RLock()
		session, exists := sessions[sessionID]
		sessionsMutex.RUnlock()

		if !exists || !session.IsActive {
			return
		}

		// 更新内存使用情况
		session.updateMemoryUsage()

		// 检查是否超过阈值
		if session.MemoryUsage > MemoryThreshold {
			fmt.Printf("会话 %s 内存使用超过阈值 (%.2f MB)，强制关闭\n", sessionID, session.MemoryUsage)
			session.Close()
			return
		}
	}
}

// CleanupInactiveSessions 清理不活跃的会话
func CleanupInactiveSessions() int {
	sessionsMutex.Lock()
	defer sessionsMutex.Unlock()

	count := 0
	for id, session := range sessions {
		if !session.IsActive || time.Since(session.StartTime) > 30*time.Minute {
			session.Close()
			delete(sessions, id)
			count++
		}
	}

	return count
}

// GetActiveSessions 获取活跃会话数量
func GetActiveSessions() int {
	sessionsMutex.RLock()
	defer sessionsMutex.RUnlock()
	return len(sessions)
}

// 初始化定期清理任务
func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			CleanupInactiveSessions()
		}
	}()
}
