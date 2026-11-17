package middleware

import (
	"net/http"
	"strings"
)

// methodField is the form field that names a POST form's real method.
// components.MethodField renders it.
const methodField = "_method"

// MethodOverride lets HTML forms reach PUT, PATCH and DELETE routes. Forms
// can only send GET and POST, so a form POSTs and names the real method in a
// hidden "_method" field (components.MethodField renders it). This rewrites
// the request's method before routing.
//
// Only POST is overridden, so a link (GET) can never become a DELETE, and
// cross-origin protection, which runs first, has already checked the POST.
func MethodOverride(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			switch m := strings.ToUpper(r.PostFormValue(methodField)); m {
			case http.MethodPut, http.MethodPatch, http.MethodDelete:
				r.Method = m
			}
		}
		next.ServeHTTP(w, r)
	})
}
