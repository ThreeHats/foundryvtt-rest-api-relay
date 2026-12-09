package ws

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

const (
	interactivePendingTimeout  = 30 * time.Second
	interactiveInactiveTimeout = 5 * time.Minute
	interactiveCleanupInterval = 15 * time.Second
)

type InteractiveSession struct {
	SessionID    string
	ClientID     string
	APIKey       string
	ConsumerConn *consumerWriter
	ConsumerID   string // stable string identity of the consumer connection. TerminateSessionsForConsumer uses it
	State        string // "pending", "active", "closed"
	CreatedAt    time.Time
	LastActivity time.Time
	Metadata     InteractiveSessionMetadata
}

type InteractiveSessionMetadata struct {
	UUID    string
	Quality float64
	Scale   float64
}

type InteractiveSessionManager struct {
	mu        sync.RWMutex
	sessions  map[string]*InteractiveSession // sessionID -> session
	maxPerKey int
}

func NewInteractiveSessionManager(maxPerKey int) *InteractiveSessionManager {
	if maxPerKey <= 0 {
		maxPerKey = 3
	}
	return &InteractiveSessionManager{
		sessions:  make(map[string]*InteractiveSession),
		maxPerKey: maxPerKey,
	}
}

// CreateSession returns an error string when the limit is reached. consumerID is
// a stable identity, so TerminateSessionsForConsumer matches by ID not pointer.
func (m *InteractiveSessionManager) CreateSession(clientID, apiKey, consumerID string, consumerConn *consumerWriter, metadata InteractiveSessionMetadata) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	count := 0
	for _, s := range m.sessions {
		if s.APIKey == apiKey && s.State != "closed" {
			count++
		}
	}
	if count >= m.maxPerKey {
		return "", fmt.Errorf("maximum interactive sessions (%d) reached for this API key", m.maxPerKey)
	}

	// A session ID is a capability: a caller that holds one drives the sheet,
	// thus it comes from crypto/rand, never from a timestamp alone.
	sessionID := "is_" + randomStr(24)
	now := time.Now()

	m.sessions[sessionID] = &InteractiveSession{
		SessionID:    sessionID,
		ClientID:     clientID,
		APIKey:       apiKey,
		ConsumerConn: consumerConn,
		ConsumerID:   consumerID,
		State:        "pending",
		CreatedAt:    now,
		LastActivity: now,
		Metadata:     metadata,
	}

	return sessionID, nil
}

func (m *InteractiveSessionManager) GetSession(sessionID string) *InteractiveSession {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sessions[sessionID]
}

func (m *InteractiveSessionManager) ActivateSession(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[sessionID]; ok && s.State == "pending" {
		s.State = "active"
		s.LastActivity = time.Now()
	}
}

func (m *InteractiveSessionManager) UpdateActivity(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[sessionID]; ok {
		s.LastActivity = time.Now()
	}
}

func (m *InteractiveSessionManager) EndSession(sessionID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[sessionID]; ok {
		s.State = "closed"
		delete(m.sessions, sessionID)
		return true
	}
	return false
}

func (m *InteractiveSessionManager) TerminateSessionsForClient(clientID string) {
	m.mu.Lock()
	var toNotify []*InteractiveSession
	for id, s := range m.sessions {
		if s.ClientID == clientID && s.State != "closed" {
			s.State = "closed"
			toNotify = append(toNotify, s)
			delete(m.sessions, id)
		}
	}
	m.mu.Unlock()

	for _, s := range toNotify {
		s.ConsumerConn.SendJSON(map[string]any{
			"type":      "interactive-session-ended",
			"sessionId": s.SessionID,
			"reason":    "foundry-disconnected",
		})
	}
}

// TerminateSessionsForConsumer returns the session IDs the caller must forward
// to Foundry as end messages.
func (m *InteractiveSessionManager) TerminateSessionsForConsumer(consumerID string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	var sessionIDs []string
	for id, s := range m.sessions {
		if s.ConsumerID == consumerID && s.State != "closed" {
			s.State = "closed"
			sessionIDs = append(sessionIDs, id)
			delete(m.sessions, id)
		}
	}
	return sessionIDs
}

func (m *InteractiveSessionManager) StartCleanupLoop(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(interactiveCleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.cleanup()
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (m *InteractiveSessionManager) cleanup() {
	m.mu.Lock()
	now := time.Now()
	// The reason is kept apart from the session: the state is "closed" when
	// the loop below reads it.
	type ended struct {
		session *InteractiveSession
		reason  string
	}
	var timedOut []ended

	for id, s := range m.sessions {
		if s.State == "closed" {
			delete(m.sessions, id)
			continue
		}
		if s.State == "pending" && now.Sub(s.CreatedAt) > interactivePendingTimeout {
			s.State = "closed"
			timedOut = append(timedOut, ended{s, "pending-timeout"})
			delete(m.sessions, id)
			continue
		}
		if s.State == "active" && now.Sub(s.LastActivity) > interactiveInactiveTimeout {
			s.State = "closed"
			timedOut = append(timedOut, ended{s, "inactivity-timeout"})
			delete(m.sessions, id)
		}
	}
	m.mu.Unlock()

	for _, e := range timedOut {
		e.session.ConsumerConn.SendJSON(map[string]any{
			"type":      "interactive-session-ended",
			"sessionId": e.session.SessionID,
			"reason":    e.reason,
		})
		log.Info().Str("sessionId", e.session.SessionID).Str("reason", e.reason).Msg("Interactive session timed out")
	}
}
