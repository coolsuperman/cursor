package login

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

// AuthSession 认证会话结构
type AuthSession struct {
	ID        string
	Cookies   []*http.Cookie
	Tokens    map[string]string
	SourceIP  string
	CreatedAt time.Time
	ExpiresAt time.Time
	Used      bool
}

// SessionManager 会话管理器
type SessionManager struct {
	sessions     map[string]*AuthSession
	mutex        sync.RWMutex
	sessionTTL   time.Duration
	cleanupTimer *time.Timer
}

var (
	manager *SessionManager
	once    sync.Once
)

// NewSessionManager 创建会话管理器单例
func NewSessionManager() *SessionManager {
	once.Do(func() {
		manager = &SessionManager{
			sessions:   make(map[string]*AuthSession),
			sessionTTL: 30 * time.Minute, // 默认30分钟过期
		}
		manager.startCleanupTimer()
	})
	return manager
}

// CreateSession 创建新的认证会话
func (sm *SessionManager) CreateSession(sourceIP string) *AuthSession {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sessionID := uuid.New().String()
	now := time.Now()
	session := &AuthSession{
		ID:        sessionID,
		Tokens:    make(map[string]string),
		SourceIP:  sourceIP,
		CreatedAt: now,
		ExpiresAt: now.Add(sm.sessionTTL),
		Used:      false,
	}

	sm.sessions[sessionID] = session
	return session
}

// GetSession 获取会话
func (sm *SessionManager) GetSession(sessionID string) (*AuthSession, error) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	session, exists := sm.sessions[sessionID]
	if !exists {
		return nil, errors.New("会话不存在")
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, errors.New("会话已过期")
	}

	return session, nil
}

// UpdateSession 更新会话凭证
func (sm *SessionManager) UpdateSession(sessionID string, cookies []*http.Cookie, tokens map[string]string) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	session, exists := sm.sessions[sessionID]
	if !exists {
		return errors.New("会话不存在")
	}

	if time.Now().After(session.ExpiresAt) {
		return errors.New("会话已过期")
	}

	// 更新凭证
	if cookies != nil {
		session.Cookies = cookies
	}
	
	if tokens != nil {
		for k, v := range tokens {
			session.Tokens[k] = v
		}
	}

	// 刷新过期时间
	session.ExpiresAt = time.Now().Add(sm.sessionTTL)
	
	return nil
}

// MarkSessionUsed 标记会话已使用
func (sm *SessionManager) MarkSessionUsed(sessionID string) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	session, exists := sm.sessions[sessionID]
	if !exists {
		return errors.New("会话不存在")
	}

	session.Used = true
	return nil
}

// DeleteSession 删除会话
func (sm *SessionManager) DeleteSession(sessionID string) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	delete(sm.sessions, sessionID)
}

// startCleanupTimer 启动清理定时器
func (sm *SessionManager) startCleanupTimer() {
	sm.cleanupTimer = time.AfterFunc(5*time.Minute, func() {
		sm.cleanupExpiredSessions()
		sm.startCleanupTimer() // 重新启动定时器
	})
}

// cleanupExpiredSessions 清理过期会话
func (sm *SessionManager) cleanupExpiredSessions() {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	now := time.Now()
	for id, session := range sm.sessions {
		if now.After(session.ExpiresAt) {
			delete(sm.sessions, id)
		}
	}
}

// GetActiveSessions 获取活跃会话数量
func (sm *SessionManager) GetActiveSessions() int {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	return len(sm.sessions)
}

// SetSessionTTL 设置会话过期时间
func (sm *SessionManager) SetSessionTTL(ttl time.Duration) {
	sm.sessionTTL = ttl
}
