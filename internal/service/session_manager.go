package service

import (
	"sync"
	"time"

	"AiChat.com/model"
	"github.com/google/uuid"
)

// 会话结构：存储单个用户的对话历史
type Session struct {
	Messages   []model.AiMessage // 消息列表：包含用户和AI的所有对话
	LastActive time.Time         // 最后活动时间（用于过期清理）
}

var (
	sessions      = make(map[string]*Session) // session_id -> 会话数据
	mu            sync.RWMutex                // 并发安全锁
	sessionExpiry = 2 * time.Hour             // 会话有效期2小时
)

// 初始化：定时清理过期会话
func init() {
	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			mu.Lock()
			for id, s := range sessions {
				if time.Since(s.LastActive) > sessionExpiry {
					delete(sessions, id)
				}
			}
			mu.Unlock()
		}
	}()
}

// 创建新会话，返回唯一ID
func NewSession() string {
	id := uuid.New().String()
	mu.Lock()
	sessions[id] = &Session{
		Messages:   []model.AiMessage{},
		LastActive: time.Now(),
	}
	mu.Unlock()
	return id
}

// 获取会话（不存在或过期返回nil）
func GetSession(id string) *Session {
	mu.RLock()
	defer mu.RUnlock()
	s, ok := sessions[id]
	if !ok || time.Since(s.LastActive) > sessionExpiry {
		return nil
	}
	return s
}

// 更新会话历史
func UpdateSession(id string, messages []model.AiMessage) {
	mu.Lock()
	defer mu.Unlock()
	if s, ok := sessions[id]; ok {
		s.Messages = messages
		s.LastActive = time.Now()
	}
}