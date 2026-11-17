// Package assets embeds the static files (CSS, JavaScript) into the binary.
package assets

import "embed"

// FS holds the static files, served under /assets/.
//
//go:embed css js
var FS embed.FS
