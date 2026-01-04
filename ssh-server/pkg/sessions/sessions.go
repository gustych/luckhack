package sessions

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"luckhack-ssh/pkg/storage"

	"github.com/charmbracelet/log"
)

const (
	// SessionTimeout is the duration of inactivity before a session expires
	SessionTimeout = 30 * time.Minute
	// CleanupInterval is how often we check for expired sessions
	CleanupInterval = 5 * time.Minute
	// TokenLength is the number of random bytes for session tokens
	TokenLength = 32
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session has expired")
	ErrInvalidToken    = errors.New("invalid session token")
)

// Session represents an active SSH session
type Session struct {
	ID           string    `json:"id"`
	TeamID       string    `json:"team_id"`
	TeamName     string    `json:"team_name"`
	Token        string    `json:"token"`
	IPAddress    string    `json:"ip_address"`
	CreatedAt    time.Time `json:"created_at"`
	LastActivity time.Time `json:"last_activity"`
	ExpiresAt    time.Time `json:"expires_at"`
	Status       string    `json:"status"` // "active", "expired", "logged_out"
}

// IsExpired checks if the session has expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt) || s.Status != "active"
}

// UpdateActivity updates the last activity time and extends expiration
func (s *Session) UpdateActivity() {
	s.LastActivity = time.Now()
	s.ExpiresAt = time.Now().Add(SessionTimeout)
}

// Manager handles session storage and lifecycle
type Manager struct {
	mu             sync.RWMutex
	sessions       map[string]*Session // session ID -> Session
	tokenIndex     map[string]string   // token -> session ID
	teamSessions   map[string][]string // team ID -> session IDs
	filepath       string
	stopCleanup    chan struct{}
	cleanupStarted bool
	store          storage.SessionRepository
}

// NewManager creates a new session manager
func NewManager(filepath string) (*Manager, error) {
	m := &Manager{
		sessions:       make(map[string]*Session),
		tokenIndex:     make(map[string]string),
		teamSessions:   make(map[string][]string),
		filepath:       filepath,
		stopCleanup:    make(chan struct{}),
		cleanupStarted: false,
		store:          nil,
	}

	if filepath == "" {
		return m, nil
	}

	// Try to load existing sessions
	if err := m.Load(); err != nil && !os.IsNotExist(err) {
		log.Warn("Failed to load sessions, starting fresh", "error", err)
	}

	// Start background cleanup
	go m.cleanupExpiredSessions()
	m.cleanupStarted = true

	return m, nil
}

// UseStore switches the manager to a storage-backed repository (disables JSON persistence).
func (m *Manager) UseStore(store storage.SessionRepository) {
	m.mu.Lock()
	m.store = store
	m.filepath = ""
	m.sessions = make(map[string]*Session)
	m.tokenIndex = make(map[string]string)
	m.teamSessions = make(map[string][]string)
	alreadyStarted := m.cleanupStarted
	if !alreadyStarted {
		m.cleanupStarted = true
		go m.cleanupExpiredSessions()
	}
	m.mu.Unlock()
}

// CreateSession creates a new session for a team
func (m *Manager) CreateSession(teamID, teamName, ipAddress string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store != nil {
		sessionID, err := generateID()
		if err != nil {
			return nil, fmt.Errorf("failed to generate session ID: %w", err)
		}
		token, err := generateToken()
		if err != nil {
			return nil, fmt.Errorf("failed to generate token: %w", err)
		}
		now := time.Now()
		session := &Session{
			ID:           sessionID,
			TeamID:       teamID,
			TeamName:     teamName,
			Token:        token,
			IPAddress:    ipAddress,
			CreatedAt:    now,
			LastActivity: now,
			ExpiresAt:    now.Add(SessionTimeout),
			Status:       "active",
		}
		if err := m.store.Create(context.Background(), toStorageSession(session)); err != nil {
			return nil, err
		}
		return session, nil
	}

	// Generate session ID and token
	sessionID, err := generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	token, err := generateToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	now := time.Now()
	session := &Session{
		ID:           sessionID,
		TeamID:       teamID,
		TeamName:     teamName,
		Token:        token,
		IPAddress:    ipAddress,
		CreatedAt:    now,
		LastActivity: now,
		ExpiresAt:    now.Add(SessionTimeout),
		Status:       "active",
	}

	m.sessions[sessionID] = session
	m.tokenIndex[token] = sessionID
	m.teamSessions[teamID] = append(m.teamSessions[teamID], sessionID)

	if err := m.saveUnlocked(); err != nil {
		// Rollback
		delete(m.sessions, sessionID)
		delete(m.tokenIndex, token)
		if sessions := m.teamSessions[teamID]; len(sessions) > 0 {
			m.teamSessions[teamID] = sessions[:len(sessions)-1]
		}
		return nil, err
	}

	log.Info("Session created",
		"session_id", sessionID,
		"team_id", teamID,
		"team_name", teamName,
		"ip", ipAddress,
		"expires_at", session.ExpiresAt.Format(time.RFC3339),
	)

	return session, nil
}

// ValidateToken validates a session token and updates activity
func (m *Manager) ValidateToken(token string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store != nil {
		ctx := context.Background()
		s, err := m.store.GetByToken(ctx, token)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return nil, ErrInvalidToken
			}
			return nil, err
		}

		session := fromStorageSession(s)
		if session.IsExpired() {
			_ = m.store.UpdateStatus(ctx, session.ID, "expired")
			return nil, ErrSessionExpired
		}

		session.UpdateActivity()
		if err := m.store.UpdateActivity(ctx, session.ID, session.LastActivity, session.ExpiresAt); err != nil {
			return nil, err
		}
		return session, nil
	}

	var session *Session
	for _, s := range m.sessions {
		if subtle.ConstantTimeCompare([]byte(s.Token), []byte(token)) == 1 {
			session = s
			break
		}
	}
	if session == nil {
		return nil, ErrInvalidToken
	}

	if session.IsExpired() {
		session.Status = "expired"
		m.saveUnlocked()
		return nil, ErrSessionExpired
	}

	// Update activity
	session.UpdateActivity()
	m.saveUnlocked()

	return session, nil
}

// GetByToken retrieves a session by token without updating activity
func (m *Manager) GetByToken(token string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.store != nil {
		s, err := m.store.GetByToken(context.Background(), token)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return nil, ErrInvalidToken
			}
			return nil, err
		}
		return fromStorageSession(s), nil
	}

	for _, session := range m.sessions {
		if subtle.ConstantTimeCompare([]byte(session.Token), []byte(token)) == 1 {
			return session, nil
		}
	}

	return nil, ErrInvalidToken
}

// GetByID retrieves a session by ID
func (m *Manager) GetByID(id string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.store != nil {
		s, err := m.store.GetByID(context.Background(), id)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return nil, ErrSessionNotFound
			}
			return nil, err
		}
		return fromStorageSession(s), nil
	}

	session, exists := m.sessions[id]
	if !exists {
		return nil, ErrSessionNotFound
	}

	return session, nil
}

// ListTeamSessions returns all sessions for a team
func (m *Manager) ListTeamSessions(teamID string) []*Session {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.store != nil {
		list, err := m.store.ListByTeam(context.Background(), teamID)
		if err != nil {
			return []*Session{}
		}
		sessions := make([]*Session, 0, len(list))
		for i := len(list) - 1; i >= 0; i-- { // ensure oldest first
			sessions = append(sessions, fromStorageSession(list[i]))
		}
		return sessions
	}

	sessionIDs, exists := m.teamSessions[teamID]
	if !exists {
		return []*Session{}
	}

	sessions := make([]*Session, 0, len(sessionIDs))
	for _, id := range sessionIDs {
		if session, ok := m.sessions[id]; ok {
			sessions = append(sessions, session)
		}
	}

	return sessions
}

// LogoutSession marks a session as logged out
func (m *Manager) LogoutSession(token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store != nil {
		ctx := context.Background()
		s, err := m.store.GetByToken(ctx, token)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return ErrInvalidToken
			}
			return err
		}
		now := time.Now()
		if err := m.store.UpdateStatus(ctx, s.ID, "logged_out"); err != nil {
			return err
		}
		_ = m.store.UpdateActivity(ctx, s.ID, now, now)

		log.Info("Session logged out",
			"session_id", s.ID,
			"team_id", s.TeamID,
		)
		return nil
	}

	sessionID, exists := m.tokenIndex[token]
	if !exists {
		return ErrInvalidToken
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	session.Status = "logged_out"
	session.ExpiresAt = time.Now()

	if err := m.saveUnlocked(); err != nil {
		return err
	}

	log.Info("Session logged out",
		"session_id", sessionID,
		"team_id", session.TeamID,
	)

	return nil
}

// ExtendSession extends the expiration time for a session
func (m *Manager) ExtendSession(token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store != nil {
		ctx := context.Background()
		s, err := m.store.GetByToken(ctx, token)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return ErrInvalidToken
			}
			return err
		}
		if time.Now().After(s.ExpiresAt) || s.Status != "active" {
			_ = m.store.UpdateStatus(ctx, s.ID, "expired")
			return ErrSessionExpired
		}
		now := time.Now()
		expires := now.Add(SessionTimeout)
		if err := m.store.UpdateActivity(ctx, s.ID, now, expires); err != nil {
			return err
		}
		log.Info("Session extended",
			"session_id", s.ID,
			"team_id", s.TeamID,
			"new_expires_at", expires.Format(time.RFC3339),
		)
		return nil
	}

	sessionID, exists := m.tokenIndex[token]
	if !exists {
		return ErrInvalidToken
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	if session.IsExpired() {
		return ErrSessionExpired
	}

	session.ExpiresAt = time.Now().Add(SessionTimeout)

	if err := m.saveUnlocked(); err != nil {
		return err
	}

	log.Info("Session extended",
		"session_id", sessionID,
		"team_id", session.TeamID,
		"new_expires_at", session.ExpiresAt.Format(time.RFC3339),
	)

	return nil
}

// cleanupExpiredSessions runs periodically to remove expired sessions
func (m *Manager) cleanupExpiredSessions() {
	ticker := time.NewTicker(CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.mu.Lock()
			if m.store != nil {
				m.mu.Unlock()
				ctx := context.Background()
				deleted, err := m.store.DeleteExpired(ctx)
				if err != nil {
					log.Warn("Failed to clean expired sessions from store", "error", err)
				} else if deleted > 0 {
					log.Info("Cleaned up expired sessions (store)", "count", deleted, "time", time.Now().Format(time.RFC3339))
				}
				continue
			}

			now := time.Now()
			cleaned := 0

			for id, session := range m.sessions {
				if session.IsExpired() {
					// Remove from all indexes
					delete(m.sessions, id)
					delete(m.tokenIndex, session.Token)

					// Remove from team sessions
					if teamSessions, ok := m.teamSessions[session.TeamID]; ok {
						filtered := make([]string, 0, len(teamSessions))
						for _, sid := range teamSessions {
							if sid != id {
								filtered = append(filtered, sid)
							}
						}
						if len(filtered) > 0 {
							m.teamSessions[session.TeamID] = filtered
						} else {
							delete(m.teamSessions, session.TeamID)
						}
					}

					cleaned++
				}
			}

			if cleaned > 0 {
				m.saveUnlocked()
				log.Info("Cleaned up expired sessions", "count", cleaned, "time", now.Format(time.RFC3339))
			}

			m.mu.Unlock()

		case <-m.stopCleanup:
			return
		}
	}
}

// Stop stops the background cleanup goroutine
func (m *Manager) Stop() {
	close(m.stopCleanup)
}

// Load reads sessions from the JSON file
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.filepath == "" || m.store != nil {
		return nil
	}

	data, err := os.ReadFile(m.filepath)
	if err != nil {
		return err
	}

	var sessions []*Session
	if err := json.Unmarshal(data, &sessions); err != nil {
		return fmt.Errorf("failed to unmarshal sessions: %w", err)
	}

	// Rebuild maps
	m.sessions = make(map[string]*Session)
	m.tokenIndex = make(map[string]string)
	m.teamSessions = make(map[string][]string)

	for _, session := range sessions {
		m.sessions[session.ID] = session
		m.tokenIndex[session.Token] = session.ID
		m.teamSessions[session.TeamID] = append(m.teamSessions[session.TeamID], session.ID)
	}

	log.Info("Sessions loaded", "count", len(sessions), "file", m.filepath)

	return nil
}

// Save writes sessions to the JSON file
func (m *Manager) Save() error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.filepath == "" || m.store != nil {
		return nil
	}
	return m.saveUnlocked()
}

// saveUnlocked saves without acquiring the lock (caller must hold lock)
func (m *Manager) saveUnlocked() error {
	sessions := make([]*Session, 0, len(m.sessions))
	for _, session := range m.sessions {
		sessions = append(sessions, session)
	}

	data, err := json.MarshalIndent(sessions, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal sessions: %w", err)
	}

	if err := os.WriteFile(m.filepath, data, 0600); err != nil {
		return fmt.Errorf("failed to write sessions file: %w", err)
	}

	return nil
}

// generateID creates a random session ID
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "sess_" + hex.EncodeToString(bytes), nil
}

// generateToken creates a cryptographically secure session token
func generateToken() (string, error) {
	bytes := make([]byte, TokenLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// toStorageSession converts a domain Session to a storage Session
func toStorageSession(session *Session) *storage.Session {
	return &storage.Session{
		ID:           session.ID,
		TeamID:       session.TeamID,
		Token:        session.Token,
		IP:           session.IPAddress,
		CreatedAt:    session.CreatedAt,
		LastActivity: session.LastActivity,
		ExpiresAt:    session.ExpiresAt,
		Status:       session.Status,
	}
}

// fromStorageSession converts a storage Session to a domain Session
// Note: TeamName is not stored in the database and must be populated separately if needed
func fromStorageSession(session *storage.Session) *Session {
	return &Session{
		ID:           session.ID,
		TeamID:       session.TeamID,
		TeamName:     "", // Not stored in DB; populate separately if needed
		Token:        session.Token,
		IPAddress:    session.IP,
		CreatedAt:    session.CreatedAt,
		LastActivity: session.LastActivity,
		ExpiresAt:    session.ExpiresAt,
		Status:       session.Status,
	}
}
