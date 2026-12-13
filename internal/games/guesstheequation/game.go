// Package guesstheequation holds the rules for Guess the Equation: find a
// hidden eight-character calculation in six tries. Every guess must itself be
// a true equation (see Check).
//
// A puzzle file holds the answer, written with * and / for times and divide:
//
//	{"equation":"6*9-7=47"}
package guesstheequation

import (
	"encoding/json"
	"errors"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

// Name is the slug.
const Name = "guess-the-equation"

// MaxTries is how many guesses a player has.
const MaxTries = 6

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidGuess = "invalid_guess"
	codeNotEquation  = "not_equation"
	codeRepeated     = "already_guessed"
	codeOver         = "game_over"
)

// Per-character scores, as sent over the wire.
const (
	correct = "correct" // right character, right spot
	present = "present" // in the equation, but elsewhere
	absent  = "absent"  // no (more) of that character
)

var errBad = errors.New("guesstheequation: bad puzzle file")

type puzzle struct {
	Equation string `json:"equation"`
}

func parse(raw json.RawMessage) (puzzle, error) {
	var p puzzle
	if err := json.Unmarshal(raw, &p); err != nil || !Check(p.Equation) {
		return puzzle{}, errBad
	}
	return p, nil
}

// score marks exact matches first, then hands out the answer's remaining
// characters left to right, so repeats are never counted twice.
func score(answer, guess string) []string {
	out := make([]string, len(guess))
	var spare [256]int
	for i := range out {
		if guess[i] == answer[i] {
			out[i] = correct
		} else {
			spare[answer[i]]++
		}
	}
	for i := range out {
		switch {
		case out[i] == correct:
		case spare[guess[i]] > 0:
			spare[guess[i]]--
			out[i] = present
		default:
			out[i] = absent
		}
	}
	return out
}

type info struct {
	Length int `json:"length"`
	Tries  int `json:"tries"`
}

type move struct {
	// Guesses is every guess so far, the new one last.
	Guesses []string `json:"guesses"`
}

type reply struct {
	Results [][]string `json:"results"`
	Status  string     `json:"status"`           // playing, won, lost
	Answer  string     `json:"answer,omitempty"` // once the game is over
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Guess the Equation" }
func (game) Blurb() string { return "Work out the hidden calculation." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	if _, err := parse(raw); err != nil {
		return nil, err
	}
	return info{Length: Length, Tries: MaxTries}, nil
}

// Move replays the guesses from the start.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	if len(m.Guesses) == 0 || len(m.Guesses) > MaxTries {
		return nil, games.Reject(codeInvalidGuess)
	}
	out := reply{Status: "playing"}
	tried := map[string]bool{}
	for _, g := range m.Guesses {
		switch {
		case out.Status != "playing":
			return nil, games.Reject(codeOver)
		case len(g) != Length || !wellFormed(g):
			return nil, games.Reject(codeInvalidGuess)
		case !Check(g):
			return nil, games.Reject(codeNotEquation)
		case tried[g]:
			return nil, games.Reject(codeRepeated)
		}
		tried[g] = true
		out.Results = append(out.Results, score(p.Equation, g))
		if g == p.Equation {
			out.Status = "won"
		} else if len(out.Results) == MaxTries {
			out.Status = "lost"
		}
	}
	if out.Status != "playing" {
		out.Answer = p.Equation
	}
	return out, nil
}
