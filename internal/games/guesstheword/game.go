package guesstheword

// This file and score.go are the rules for scoring a guess.
//
// # Scoring API and its trust model
//
// The server is stateless in M1: there are no sessions, and the browser keeps
// its game state in localStorage. The server therefore cannot count a
// player's attempts itself. Instead the client reports which attempt (1-6) a
// guess is, and the server reveals the answer only when the guess solves the
// puzzle or the reported attempt is the last one (MaxAttempts).
//
// Trade-off, accepted for a casual team game: a client can lie about the
// attempt number (send attempt 6 on its first guess and read the answer), and
// anyone can simply guess repeatedly within the rate limit. The server never
// sends the answer for any other reason, so a player who plays honestly never
// sees it early. If the game ever needs to resist cheating, add server-side
// sessions; see docs/security.md ("Accepted risks").

import "encoding/json"

// MaxAttempts is how many guesses a player gets.
const MaxAttempts = 6

// Game is the name used for puzzle files (puzzles/guess-the-word/...) and API
// routes.
const Game = "guess-the-word"

// Puzzle is the decoded daily puzzle file. Never send it to a browser.
type Puzzle struct {
	Answer string `json:"answer"`
}

// ParsePuzzle decodes a puzzle file's raw JSON and checks that the answer is
// five letters A-Z.
func ParsePuzzle(raw json.RawMessage) (Puzzle, error) {
	var p Puzzle
	if err := json.Unmarshal(raw, &p); err != nil {
		return Puzzle{}, ErrBadPuzzle
	}
	if !validShape(p.Answer) {
		return Puzzle{}, ErrBadPuzzle
	}
	return p, nil
}
