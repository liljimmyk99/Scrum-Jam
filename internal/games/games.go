// Package games defines what a daily game must provide and keeps the list of
// games. Guess the Word predates it and keeps its own handlers; every other
// game implements Game, registers itself from init, and is imported in
// internal/games/all.
//
// # Trust model
//
// The server holds no sessions. A game that needs progress (mistakes, swaps
// used) has the browser send its history with each move and replays it, so the
// same request always gets the same answer. A client can edit its history; see
// docs/security.md ("Accepted risks"). The solution must never appear in Info
// or in a Move reply before the game has ended.
package games

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"sort"
)

// Game is one daily game.
type Game interface {
	// Name is the slug used for puzzle folders, API routes and the page
	// (/<slug>.html).
	Name() string
	// Title is the player-facing name.
	Title() string
	// Blurb is the one-line description shown in the game list.
	Blurb() string
	// Validate reports whether raw is a well-formed, solvable puzzle.
	Validate(raw json.RawMessage) error
	// Info returns the spoiler-free data the page needs before the first move.
	Info(raw json.RawMessage) (any, error)
	// Move applies one move. body is the request's JSON value. A *Rejected
	// error is the client's fault (400 with its code); anything else is a 500.
	Move(raw json.RawMessage, body []byte) (any, error)
}

// Worded is implemented by games whose puzzle file holds words that are not
// plain text in it (a crossword's down entries), so the authoring checks can
// see every word a player meets.
type Worded interface {
	// Words returns those words for a valid puzzle.
	Words(raw json.RawMessage) ([]string, error)
}

// Rejected is a move the client should not have sent.
type Rejected struct{ Code string }

func (r *Rejected) Error() string { return "games: move rejected: " + r.Code }

// Reject returns a *Rejected with a machine-readable code. Never put user
// input in the code.
func Reject(code string) error { return &Rejected{Code: code} }

// CodeBadMove is the code for a move body that does not decode.
const CodeBadMove = "invalid_move"

// Decode decodes a move body into v, rejecting unknown fields and trailing
// data.
func Decode(body []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return Reject(CodeBadMove)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Reject(CodeBadMove)
	}
	return nil
}

var (
	nameRE   = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	registry = map[string]Game{}
)

// Register adds a game. Call it from init; it panics on a bad or repeated name.
func Register(g Game) {
	name := g.Name()
	if _, dup := registry[name]; dup || !nameRE.MatchString(name) {
		panic("games: bad or duplicate game name " + name)
	}
	registry[name] = g
}

// Lookup returns the game with that slug.
func Lookup(name string) (Game, bool) {
	g, ok := registry[name]
	return g, ok
}

// All returns the registered games, sorted by slug.
func All() []Game {
	out := make([]Game, 0, len(registry))
	for _, g := range registry {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}
