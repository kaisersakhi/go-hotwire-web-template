// Package handlers holds the HTTP handlers (controllers). Each handler
// parses input, calls one service method, and renders or redirects.
package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
	"example.com/app/internal/web/paths"
	"example.com/app/internal/web/session"
	"example.com/app/internal/web/views/errorview"
	"example.com/app/internal/web/views/layouts"
)

// Func is an HTTP handler that returns an error instead of writing one.
// Base.Handle turns it into an http.HandlerFunc.
type Func func(w http.ResponseWriter, r *http.Request) error

// Base holds what every handler needs. Handler structs embed it.
type Base struct {
	Logger   *slog.Logger
	Sessions *session.Manager
}

// Handle adapts fn to http.HandlerFunc and maps its error to a response.
// This is the one place domain errors become HTTP statuses.
func (b *Base) Handle(fn Func) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			b.handleError(w, r, err)
		}
	}
}

func (b *Base) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, apperr.ErrUnauthorized):
		b.Sessions.Flash(r.Context(), "Please sign in to continue.")
		http.Redirect(w, r, paths.SignIn(), http.StatusSeeOther)
	case errors.Is(err, apperr.ErrNotFound):
		b.renderError(w, r, http.StatusNotFound, "Not found", "We couldn't find what you were looking for.")
	case errors.Is(err, apperr.ErrForbidden):
		b.renderError(w, r, http.StatusForbidden, "Not allowed", "You don't have permission to do that.")
	default:
		b.Logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		b.renderError(w, r, http.StatusInternalServerError, "Something went wrong", "Please try again in a moment.")
	}
}

func (b *Base) renderError(w http.ResponseWriter, r *http.Request, status int, title, message string) {
	page := errorview.Page(b.Page(r, title), message)
	if err := b.Render(w, r, status, page); err != nil {
		b.Logger.ErrorContext(r.Context(), "render error page", "error", err)
		http.Error(w, http.StatusText(status), status)
	}
}

// Render writes c as an HTML response with the given status. It renders
// into a buffer first, so a template error never sends half a page.
func (b *Base) Render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) error {
	var buf bytes.Buffer
	if err := c.Render(r.Context(), &buf); err != nil {
		return fmt.Errorf("render: %w", err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := buf.WriteTo(w)
	return err
}

// Redirect sends a 303 See Other to url, which Turbo requires after a form
// submission. A non-empty flash is shown on the next page.
func (b *Base) Redirect(w http.ResponseWriter, r *http.Request, url, flash string) error {
	if flash != "" {
		b.Sessions.Flash(r.Context(), flash)
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
	return nil
}

// Page returns the layout data for a page titled title.
func (b *Base) Page(r *http.Request, title string) layouts.Page {
	return layouts.Page{
		Title: title,
		User:  auth.CurrentUser(r.Context()),
		Flash: b.Sessions.PopFlash(r.Context()),
	}
}

// pathID parses the {id} URL parameter. An invalid ID is treated as a
// missing record.
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id <= 0 {
		return 0, apperr.ErrNotFound
	}
	return id, nil
}
