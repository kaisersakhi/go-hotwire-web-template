// Package layouts holds the page layouts every page renders inside.
package layouts

import "example.com/app/internal/auth"

// Page is the data every layout needs.
type Page struct {
	Title string
	User  auth.User
	Flash string
}

// importMap maps bare JavaScript imports to URLs, so the browser loads
// Turbo, Stimulus and our controllers without a bundler. Pin exact versions.
const importMap = `<script type="importmap">
{
  "imports": {
    "@hotwired/turbo": "https://cdn.jsdelivr.net/npm/@hotwired/turbo@8.0.12/+esm",
    "@hotwired/stimulus": "https://cdn.jsdelivr.net/npm/@hotwired/stimulus@3.2.2/+esm",
    "controllers/": "/assets/js/controllers/"
  }
}
</script>`
