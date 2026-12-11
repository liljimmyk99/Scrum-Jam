// Package web holds the static front end, embedded into the binary.
package web

import "embed"

// Files is the site root: *.html, css/, js/.
//
//go:embed *.html css js
var Files embed.FS
