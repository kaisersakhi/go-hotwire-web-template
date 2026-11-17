// Package authview renders the sign-up and sign-in pages.
package authview

import "example.com/app/internal/apperr"

// SignUpForm is what the sign-up page shows.
type SignUpForm struct {
	Email  string
	Errors apperr.ValidationErrors
}

// SignInForm is what the sign-in page shows. Sign-in errors are deliberately
// vague, so there is one message rather than one per field.
type SignInForm struct {
	Email string
	Error string
}
