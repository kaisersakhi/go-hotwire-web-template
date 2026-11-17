// Package turbo speaks the server side of the Hotwire Turbo protocol.
package turbo

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"github.com/a-h/templ"
)

// StreamContentType is the media type of a Turbo Stream response.
const StreamContentType = "text/vnd.turbo-stream.html"

// WantsStream reports whether the request accepts a Turbo Stream response.
// Turbo adds this to the Accept header of form submissions.
func WantsStream(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), StreamContentType)
}

// DOMID returns the element ID for a record, such as "post_42". Use it for
// both Turbo Frame IDs and Turbo Stream targets.
func DOMID(prefix string, id int64) string {
	return fmt.Sprintf("%s_%d", prefix, id)
}

// Stream writes a Turbo Stream response made of streams, built with
// Append, Prepend, Replace, Update and Remove.
func Stream(w http.ResponseWriter, r *http.Request, streams ...templ.Component) error {
	var buf bytes.Buffer

	for _, s := range streams {
		if err := s.Render(r.Context(), &buf); err != nil {
			return fmt.Errorf("render turbo stream: %w", err)
		}
	}

	w.Header().Set("Content-Type", StreamContentType+"; charset=utf-8")
	_, err := buf.WriteTo(w)

	return err
}
