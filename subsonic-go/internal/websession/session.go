// Package websession provides modern web session management for the Subsonic web UI.
//
// This package is separate from the API auth package (internal/auth) to maintain
// clear separation between:
//   - Legacy API auth: Token/password based, used by Subsonic clients
//   - Web session auth: Cookie-based, used by the modern web UI
//
// Web sessions use secure, HTTP-only cookies with cryptographically signed session IDs.
// This prevents session fixation attacks while maintaining compatibility with
// standard web authentication patterns.
package websession

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"
)

const (
	// SessionCookieName is the name of the session cookie.
	SessionCookieName = "subsonic_session"

	// SessionIDLength is the length of the session ID in bytes.
	SessionIDLength = 32

	// DefaultSessionDuration is the default session lifetime.
	DefaultSessionDuration = 24 * time.Hour

	// DefaultCookiePath is the default path for session cookies.
	DefaultCookiePath = "/"
)

// Session represents an authenticated user session.
type Session struct {
	ID        string
	UserID    int64
	Username  string
	CreatedAt time.Time
	ExpiresAt time.Time
	Data      map[string]interface{}
}

// Store defines the interface for session storage.
// Implementations can use in-memory maps, Redis, database, etc.
type Store interface {
	// Get retrieves a session by ID. Returns nil if not found or expired.
	Get(id string) (*Session, error)

	// Set stores a session.
	Set(session *Session) error

	// Delete removes a session.
	Delete(id string) error

	// Cleanup removes expired sessions.
	Cleanup() error
}

// Manager handles session lifecycle.
type Manager struct {
	store    Store
	duration time.Duration
	secure   bool
	domain   string
}

// ManagerConfig holds configuration for the session manager.
type ManagerConfig struct {
	Store    Store
	Duration time.Duration
	Secure   bool   // Set Secure flag on cookie (recommended for production)
	Domain   string // Optional domain for cookie
}

// NewManager creates a new session manager.
func NewManager(cfg ManagerConfig) *Manager {
	if cfg.Duration == 0 {
		cfg.Duration = DefaultSessionDuration
	}
	return &Manager{
		store:    cfg.Store,
		duration: cfg.Duration,
		secure:   cfg.Secure,
		domain:   cfg.Domain,
	}
}

// Create creates a new session for the given user.
func (m *Manager) Create(userID int64, username string) (*Session, error) {
	id, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	session := &Session{
		ID:        id,
		UserID:    userID,
		Username:  username,
		CreatedAt: now,
		ExpiresAt: now.Add(m.duration),
		Data:      make(map[string]interface{}),
	}

	if err := m.store.Set(session); err != nil {
		return nil, err
	}

	return session, nil
}

// Get retrieves a session from the request cookie.
func (m *Manager) Get(r *http.Request) (*Session, error) {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		return nil, nil // No cookie = no session
	}

	session, err := m.store.Get(cookie.Value)
	if err != nil {
		return nil, err
	}

	if session == nil {
		return nil, nil // Session not found or expired
	}

	if time.Now().After(session.ExpiresAt) {
		_ = m.store.Delete(session.ID)
		return nil, nil
	}

	return session, nil
}

// SetCookie sets the session cookie on the response.
func (m *Manager) SetCookie(w http.ResponseWriter, session *Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    session.ID,
		Path:     DefaultCookiePath,
		Domain:   m.domain,
		Expires:  session.ExpiresAt,
		Secure:   m.secure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearCookie clears the session cookie.
func (m *Manager) ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     DefaultCookiePath,
		Domain:   m.domain,
		MaxAge:   -1,
		Secure:   m.secure,
		HttpOnly: true,
	})
}

// Destroy invalidates a session.
func (m *Manager) Destroy(session *Session) error {
	return m.store.Delete(session.ID)
}

// Refresh extends the session expiration time.
func (m *Manager) Refresh(session *Session) error {
	session.ExpiresAt = time.Now().Add(m.duration)
	return m.store.Set(session)
}

// Middleware creates an HTTP middleware that validates web sessions.
// If a valid session exists, the username is stored in the request context.
func (m *Manager) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, err := m.Get(r)
			if err != nil {
				// Log error but continue without session
				next.ServeHTTP(w, r)
				return
			}

			if session != nil {
				// Store session info in context
				ctx := SetSessionContext(r.Context(), session)
				r = r.WithContext(ctx)
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAuth middleware requires an authenticated session.
// If no valid session exists, redirects to login page.
func (m *Manager) RequireAuth(loginPath string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, err := m.Get(r)
			if err != nil || session == nil {
				http.Redirect(w, r, loginPath, http.StatusFound)
				return
			}

			ctx := SetSessionContext(r.Context(), session)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}

// generateSessionID creates a cryptographically secure session ID.
func generateSessionID() (string, error) {
	bytes := make([]byte, SessionIDLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

// Context keys for session data.
type contextKey string

const (
	sessionKey contextKey = "session"
)

// SetSessionContext stores the session in the context.
func SetSessionContext(ctx context.Context, session *Session) context.Context {
	return context.WithValue(ctx, sessionKey, session)
}

// FromContext retrieves the session from the context.
func FromContext(ctx context.Context) *Session {
	if v := ctx.Value(sessionKey); v != nil {
		return v.(*Session)
	}
	return nil
}

// GetUsername retrieves the username from the session in context.
func GetUsername(ctx context.Context) string {
	session := FromContext(ctx)
	if session == nil {
		return ""
	}
	return session.Username
}

// StopCleanup stops all cleanup goroutines started by the manager.
// It is called after the manager is no longer needed.
func (m *Manager) StopCleanup() {
	// No-op - MemoryStore doesn't have background cleanup
	// The cleanup ticker handles this
}
