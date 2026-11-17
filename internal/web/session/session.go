// Package session wraps the session manager with the few operations the app
// needs: signing in and out, and one-time flash messages.
package session

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
)

const (
	userIDKey = "user_id"
	flashKey  = "flash"
)

// Manager stores per-visitor state in a server-side session.
type Manager struct {
	*scs.SessionManager
}

// New returns a Manager that keeps sessions in store for lifetime. Set
// secure in production so the cookie is only sent over HTTPS.
func New(store scs.Store, lifetime time.Duration, secure bool) *Manager {
	sm := scs.New()
	sm.Store = store
	sm.Lifetime = lifetime
	sm.Cookie.Name = "session"
	sm.Cookie.HttpOnly = true
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Secure = secure
	return &Manager{SessionManager: sm}
}

// SignIn records userID as signed in. It issues a new session token first,
// which prevents session fixation.
func (m *Manager) SignIn(ctx context.Context, userID int64) error {
	if err := m.RenewToken(ctx); err != nil {
		return fmt.Errorf("sign in: %w", err)
	}
	m.Put(ctx, userIDKey, userID)
	return nil
}

// SignOut forgets the signed-in user and issues a new session token.
func (m *Manager) SignOut(ctx context.Context) error {
	if err := m.RenewToken(ctx); err != nil {
		return fmt.Errorf("sign out: %w", err)
	}
	m.Remove(ctx, userIDKey)
	return nil
}

// UserID returns the signed-in user's ID, or 0 for an anonymous visitor.
func (m *Manager) UserID(ctx context.Context) int64 {
	return m.GetInt64(ctx, userIDKey)
}

// Flash stores a message to show on the next page the visitor sees.
func (m *Manager) Flash(ctx context.Context, msg string) {
	m.Put(ctx, flashKey, msg)
}

// PopFlash returns the pending flash message and clears it.
func (m *Manager) PopFlash(ctx context.Context) string {
	return m.PopString(ctx, flashKey)
}
