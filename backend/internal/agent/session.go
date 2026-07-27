package agent

import (
	"sync"
	"time"

	"nl-to-sql-platform/backend/internal/models"
)

type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*models.AgentSession
}

func NewSessionStore() *SessionStore {
	return &SessionStore{sessions: make(map[string]*models.AgentSession)}
}

func (s *SessionStore) GetOrCreate(id string) *models.AgentSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		return sess
	}
	sess := &models.AgentSession{
		ID:        id,
		Messages:  []models.AgentMessage{},
		Steps:     []models.AgentStep{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.sessions[id] = sess
	return sess
}

func (s *SessionStore) Get(id string) (*models.AgentSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[id]
	return sess, ok
}

func (s *SessionStore) AppendMessage(id string, msg models.AgentMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		sess.Messages = append(sess.Messages, msg)
		sess.UpdatedAt = time.Now()
	}
}

func (s *SessionStore) AppendSteps(id string, steps []models.AgentStep) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		sess.Steps = append(sess.Steps, steps...)
		sess.UpdatedAt = time.Now()
	}
}

func (s *SessionStore) RecentContext(id string, limit int) []models.AgentMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[id]
	if !ok || len(sess.Messages) == 0 {
		return nil
	}
	if len(sess.Messages) <= limit {
		return sess.Messages
	}
	return sess.Messages[len(sess.Messages)-limit:]
}
