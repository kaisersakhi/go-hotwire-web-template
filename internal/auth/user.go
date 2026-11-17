// Package auth handles users: signing up, checking passwords, and carrying
// the current user through a request's context.
package auth

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

// User is a person who can sign in. The zero User is an anonymous visitor,
// so code can always ask a User questions without checking for nil.
type User struct {
	bun.BaseModel `bun:"table:users"`

	ID           int64     `bun:",pk,autoincrement"`
	Email        string    `bun:",notnull"`
	PasswordHash string    `bun:",notnull"`
	Admin        bool      `bun:",notnull"`
	CreatedAt    time.Time `bun:",notnull"`
	UpdatedAt    time.Time `bun:",notnull"`
}

// IsSignedIn reports whether u is a real user rather than an anonymous visitor.
func (u User) IsSignedIn() bool {
	return u.ID != 0
}

type contextKey struct{}

// WithUser returns a copy of ctx carrying u as the current user.
func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, contextKey{}, u)
}

// CurrentUser returns the user stored in ctx, or the zero (anonymous) User.
func CurrentUser(ctx context.Context) User {
	u, _ := ctx.Value(contextKey{}).(User)
	return u
}
