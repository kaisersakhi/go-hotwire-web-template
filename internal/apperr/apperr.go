// Package apperr defines the domain errors shared by every feature.
//
// Services return these errors; the web layer maps them to HTTP responses in
// one place (see web/handlers.Base).
package apperr

import (
	"errors"
	"maps"
	"slices"
	"strings"
)

var (
	// ErrNotFound means the record does not exist, or the actor may not know
	// that it exists.
	ErrNotFound = errors.New("not found")

	// ErrForbidden means the actor is not allowed to perform the action.
	ErrForbidden = errors.New("forbidden")

	// ErrUnauthorized means the action requires a signed-in user.
	ErrUnauthorized = errors.New("unauthorized")
)

// ValidationErrors maps a field name to a message describing what is wrong
// with it. It is an error so services can return it like any other.
type ValidationErrors map[string]string

// Error lists every invalid field, sorted for stable output.
func (v ValidationErrors) Error() string {
	var b strings.Builder
	b.WriteString("validation failed:")
	for _, field := range slices.Sorted(maps.Keys(v)) {
		b.WriteString(" " + field + " " + v[field] + ";")
	}
	return b.String()
}

// Err returns v as an error, or nil when there are no errors. Use it as the
// last line of a Validate method so a valid input returns a true nil.
func (v ValidationErrors) Err() error {
	if len(v) == 0 {
		return nil
	}
	return v
}
