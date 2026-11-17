package handlers

import (
	"errors"
	"net/http"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
	"example.com/app/internal/web/paths"
	"example.com/app/internal/web/views/authview"
)

// Accounts handles signing up, signing in and signing out.
type Accounts struct {
	*Base
	users *auth.Service
}

// NewAccounts returns the account handlers.
func NewAccounts(b *Base, users *auth.Service) *Accounts {
	return &Accounts{Base: b, users: users}
}

// NewRegistration shows the sign-up form.
func (h *Accounts) NewRegistration(w http.ResponseWriter, r *http.Request) error {
	return h.Render(w, r, http.StatusOK, authview.SignUp(h.Page(r, "Sign up"), authview.SignUpForm{}))
}

// CreateRegistration creates an account and signs it in.
func (h *Accounts) CreateRegistration(w http.ResponseWriter, r *http.Request) error {
	in := auth.SignUpInput{
		Email:    r.PostFormValue("email"),
		Password: r.PostFormValue("password"),
	}

	u, err := h.users.SignUp(r.Context(), in)
	if verrs, ok := errors.AsType[apperr.ValidationErrors](err); ok {
		form := authview.SignUpForm{Email: in.Email, Errors: verrs}
		return h.Render(w, r, http.StatusUnprocessableEntity, authview.SignUp(h.Page(r, "Sign up"), form))
	}
	if err != nil {
		return err
	}

	if err := h.Sessions.SignIn(r.Context(), u.ID); err != nil {
		return err
	}
	return h.Redirect(w, r, paths.Root(), "Welcome! Your account is ready.")
}

// NewSession shows the sign-in form.
func (h *Accounts) NewSession(w http.ResponseWriter, r *http.Request) error {
	return h.Render(w, r, http.StatusOK, authview.SignIn(h.Page(r, "Sign in"), authview.SignInForm{}))
}

// CreateSession signs a user in.
func (h *Accounts) CreateSession(w http.ResponseWriter, r *http.Request) error {
	email := r.PostFormValue("email")

	u, err := h.users.Authenticate(r.Context(), email, r.PostFormValue("password"))
	if errors.Is(err, auth.ErrInvalidCredentials) {
		form := authview.SignInForm{Email: email, Error: "Invalid email or password."}
		return h.Render(w, r, http.StatusUnprocessableEntity, authview.SignIn(h.Page(r, "Sign in"), form))
	}
	if err != nil {
		return err
	}

	if err := h.Sessions.SignIn(r.Context(), u.ID); err != nil {
		return err
	}
	return h.Redirect(w, r, paths.Root(), "Signed in.")
}

// DestroySession signs the current user out.
func (h *Accounts) DestroySession(w http.ResponseWriter, r *http.Request) error {
	if err := h.Sessions.SignOut(r.Context()); err != nil {
		return err
	}
	return h.Redirect(w, r, paths.Root(), "Signed out.")
}
