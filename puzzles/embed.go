// Package puzzlefiles embeds the daily puzzle files into the binary. The file
// convention is described in internal/puzzles, which reads them.
//
// Puzzles added or edited here reach a running server only after a rebuild.
// A new game needs its folder added to the go:embed line.
package puzzlefiles

import "embed"

// Files is rooted at the puzzles directory: <game>/YYYY-MM-DD.json.
//
//go:embed guess-the-word/*.json
var Files embed.FS
