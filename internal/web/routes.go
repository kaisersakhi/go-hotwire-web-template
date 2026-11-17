// Package web is the HTTP layer: routing, middleware, handlers and views.
package web

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"example.com/app/assets"
	"example.com/app/internal/auth"
	"example.com/app/internal/posts"
	"example.com/app/internal/web/handlers"
	"example.com/app/internal/web/middleware"
	"example.com/app/internal/web/session"
)

// Deps are the services the HTTP layer needs. main.go builds them.
type Deps struct {
	Logger   *slog.Logger
	Sessions *session.Manager
	Users    *auth.Service
	Posts    *posts.Service
}

// NewRouter returns the application's HTTP handler. Every route is declared
// here, grouped by who may reach it.
func NewRouter(d Deps) http.Handler {
	base := &handlers.Base{Logger: d.Logger, Sessions: d.Sessions}
	accounts := handlers.NewAccounts(base, d.Users)
	postsH := handlers.NewPosts(base, d.Posts)
	h := base.Handle

	r := chi.NewRouter()
	r.Use(middleware.Logger(d.Logger), middleware.Recoverer(d.Logger), middleware.MethodOverride)

	r.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServerFS(assets.FS)))

	r.Group(func(r chi.Router) {
		r.Use(d.Sessions.LoadAndSave, middleware.LoadUser(d.Logger, d.Sessions, d.Users))

		// Public.
		r.Get("/", h(postsH.Index))
		r.Get("/sign_up", h(accounts.NewRegistration))
		r.Post("/sign_up", h(accounts.CreateRegistration))
		r.Get("/sign_in", h(accounts.NewSession))
		r.Post("/sign_in", h(accounts.CreateSession))
		r.Get("/posts", h(postsH.Index))
		r.Get("/posts/{id}", h(postsH.Show))

		// Signed in.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireUser(d.Sessions))

			r.Delete("/sign_out", h(accounts.DestroySession))
			r.Get("/posts/new", h(postsH.New))
			r.Post("/posts", h(postsH.Create))
			r.Get("/posts/{id}/edit", h(postsH.Edit))
			r.Patch("/posts/{id}", h(postsH.Update))
			r.Delete("/posts/{id}", h(postsH.Delete))
			r.Patch("/posts/{id}/publish", h(postsH.Publish))
		})
	})

	// Rejects cross-origin state-changing requests (CSRF) using the
	// browser's Sec-Fetch-Site and Origin headers.
	return http.NewCrossOriginProtection().Handler(r)
}
