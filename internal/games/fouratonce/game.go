// Package fouratonce holds the rules for Four at Once: find four five-letter
// words in nine tries, with every guess scored against all four.
//
// A puzzle file lists the four answers in board order:
//
//	{"answers":["MERGE","LLAMA","PIZZA","EMAIL"]}
//
// Scoring and word lists are those of Guess the Word.
package fouratonce

import (
	"encoding/json"
	"errors"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
)

// Name is the slug.
const Name = "four-at-once"

const (
	// Boards is how many words are hidden.
	Boards = 4
	// MaxGuesses is how many tries a player gets.
	MaxGuesses = 9
)

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidGuess = "invalid_guess"
	codeNotInList    = "not_in_word_list"
	codeRepeated     = "already_guessed"
	codeOver         = "game_over"
)

var errBad = errors.New("fouratonce: bad puzzle file")

type puzzle struct {
	Answers []string `json:"answers"`
}

func parse(raw json.RawMessage) (puzzle, error) {
	var p puzzle
	if err := json.Unmarshal(raw, &p); err != nil || len(p.Answers) != Boards {
		return puzzle{}, errBad
	}
	seen := map[string]bool{}
	for _, a := range p.Answers {
		// IsAllowed also requires five uppercase letters; an answer outside
		// the list could never be guessed.
		if !guesstheword.IsAllowed(a) || seen[a] {
			return puzzle{}, errBad
		}
		seen[a] = true
	}
	return p, nil
}

type info struct {
	Boards int `json:"boards"`
	Tries  int `json:"tries"`
}

type move struct {
	// Guesses is every guess so far, the new one last.
	Guesses []string `json:"guesses"`
}

type board struct {
	// Results scores the guesses in order, stopping at the one that solved the
	// board.
	Results [][guesstheword.WordLength]guesstheword.Result `json:"results"`
	// SolvedOn is the 1-based guess number that solved the board, or 0.
	SolvedOn int `json:"solvedOn"`
}

type reply struct {
	Boards  []board  `json:"boards"`
	Status  string   `json:"status"`            // playing, won, lost
	Answers []string `json:"answers,omitempty"` // once the game is over
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Four at Once" }
func (game) Blurb() string { return "Four word grids, one set of guesses." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	if _, err := parse(raw); err != nil {
		return nil, err
	}
	return info{Boards: Boards, Tries: MaxGuesses}, nil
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
	if len(m.Guesses) == 0 || len(m.Guesses) > MaxGuesses {
		return nil, games.Reject(codeInvalidGuess)
	}
	out := reply{Boards: make([]board, Boards), Status: "playing"}
	for i := range out.Boards {
		out.Boards[i].Results = [][guesstheword.WordLength]guesstheword.Result{}
	}
	tried := map[string]bool{}
	solved := 0
	for n, raw := range m.Guesses {
		if out.Status != "playing" {
			return nil, games.Reject(codeOver)
		}
		guess, err := guesstheword.CheckGuess(raw)
		switch {
		case errors.Is(err, guesstheword.ErrNotInList):
			return nil, games.Reject(codeNotInList)
		case err != nil:
			return nil, games.Reject(codeInvalidGuess)
		case tried[guess]:
			return nil, games.Reject(codeRepeated)
		}
		tried[guess] = true
		for i := range out.Boards {
			b := &out.Boards[i]
			if b.SolvedOn != 0 {
				continue
			}
			res := guesstheword.Score(p.Answers[i], guess)
			b.Results = append(b.Results, res)
			if guesstheword.Solved(res) {
				b.SolvedOn = n + 1
				solved++
			}
		}
		if solved == Boards {
			out.Status = "won"
		} else if n+1 == MaxGuesses {
			out.Status = "lost"
		}
	}
	if out.Status != "playing" {
		out.Answers = p.Answers
	}
	return out, nil
}
