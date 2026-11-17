package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
	"example.com/app/internal/web/paths"
	"example.com/app/internal/web/session"
)

// UserFinder loads a user by ID. *auth.Service satisfies it.
type UserFinder interface {
	Find(ctx context.Context, id int64) (auth.User, error)
}

// LoadUser puts the signed-in user into the request context, where
// auth.CurrentUser finds it. Anonymous visitors get the zero User.
func LoadUser(logger *slog.Logger, sessions *session.Manager, users UserFinder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			id := sessions.UserID(ctx)
			if id == 0 {
				next.ServeHTTP(w, r)
				return
			}

			u, err := users.Find(ctx, id)
			switch {
			case errors.Is(err, apperr.ErrNotFound):
				// The user was deleted; forget them.
				if err := sessions.SignOut(ctx); err != nil {
					logger.ErrorContext(ctx, "sign out deleted user", "error", err)
				}
			case err != nil:
				logger.ErrorContext(ctx, "load current user", "user_id", id, "error", err)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			default:
				r = r.WithContext(auth.WithUser(ctx, u))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireUser redirects anonymous visitors to the sign-in page. It checks
// authentication only; services enforce authorization.
func RequireUser(sessions *session.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !auth.CurrentUser(r.Context()).IsSignedIn() {
				sessions.Flash(r.Context(), "Please sign in to continue.")
				http.Redirect(w, r, paths.SignIn(), http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
