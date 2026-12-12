// Package puzzlefiles embeds the daily puzzle files into the binary. The file
// convention is described in internal/puzzles, which reads them.
//
// Puzzles added or edited here reach a running server only after a rebuild.
// Every <game>/*.json is picked up; a new game needs no change here.
package puzzlefiles

import "embed"

// Files is rooted at the puzzles directory: <game>/YYYY-MM-DD.json.
//
//go:embed */*.json
var Files embed.FS
