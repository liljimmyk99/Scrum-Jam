// Package wordhunt holds the rules for Word Hunt: find words of four or more
// letters by linking touching tiles of a 4x4 grid, one point per letter.
//
// A puzzle file holds the grid and every accepted word, computed by
// tools/genpuzzles, so the server needs no dictionary:
//
//	{"grid":["STAN","PRID","LANE","KEYS"],"words":"LANE PLAN ...","bonus":"LEYS ..."}
//
// "words" are common words: they make up the total, the percentage and the list
// of missed words. "bonus" are rarer dictionary words: they are accepted and
// score points, but are never shown to a player who did not find them.
package wordhunt

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordvec"
)

// Name is the slug.
const Name = "word-hunt"

const (
	// MinLength is the shortest word that counts.
	MinLength = 4
	// MaxFoundBytes bounds the JSON list of every accepted word, so that any
	// found list fits in the server's 4 KiB move body.
	MaxFoundBytes = 4000
	// maxMissed is how many missed words the ending shows.
	maxMissed = 40
)

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidWord  = "invalid_word"
	codeInvalidFound = "invalid_found"
)

var errBad = errors.New("wordhunt: bad puzzle file")

// File is the puzzle file.
type File struct {
	Grid  []string `json:"grid"`
	Words string   `json:"words"`
	Bonus string   `json:"bonus"`
}

// FoundBytes is the room a word takes in the JSON found list.
func FoundBytes(word string) int { return len(word) + len(`"",`) }

type puzzle struct {
	rows   []string
	grid   Grid
	common []string
	// bonus reports, for every accepted word, whether it is a bonus word.
	bonus map[string]bool
}

func (p puzzle) total() int {
	n := 0
	for _, w := range p.common {
		n += len(w)
	}
	return n
}

// upper reports whether s is only A-Z.
func upper(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

func wellFormed(word string) bool {
	return len(word) >= MinLength && len(word) <= cells && upper(word)
}

func parse(raw json.RawMessage) (puzzle, error) {
	var f File
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Grid) != Size {
		return puzzle{}, errBad
	}
	p := puzzle{rows: f.Grid, common: strings.Fields(f.Words), bonus: map[string]bool{}}
	for r, row := range f.Grid {
		if len(row) != Size || !upper(row) {
			return puzzle{}, errBad
		}
		copy(p.grid[r*Size:], row)
	}
	size := 0
	for i, list := range [][]string{p.common, strings.Fields(f.Bonus)} {
		for _, w := range list {
			_, dup := p.bonus[w]
			if dup || !wellFormed(w) || !p.grid.Traceable(w) || wordvec.Blocked(w) {
				return puzzle{}, errBad
			}
			p.bonus[w] = i == 1
			size += FoundBytes(w)
		}
	}
	if len(p.common) == 0 || size > MaxFoundBytes {
		return puzzle{}, errBad
	}
	return p, nil
}

type info struct {
	Grid      []string `json:"grid"`
	MinLength int      `json:"minLength"`
	Words     int      `json:"words"`  // how many common words there are
	Points    int      `json:"points"` // and what they are worth
}

type move struct {
	// Word checks one word.
	Word string `json:"word,omitempty"`
	// Finish ends the game with the words in Found.
	Finish bool     `json:"finish,omitempty"`
	Found  []string `json:"found,omitempty"`
}

type checked struct {
	Word   string `json:"word"`
	Valid  bool   `json:"valid"`
	Points int    `json:"points"`
	Bonus  bool   `json:"bonus"`
}

type ending struct {
	Status  string `json:"status"` // always finished
	Words   int    `json:"words"`  // words found, bonus ones included
	Points  int    `json:"points"` // their points
	Percent int    `json:"percent"`
	// Common words only from here on.
	CommonWords  int      `json:"commonWords"`
	CommonFound  int      `json:"commonFound"`
	CommonPoints int      `json:"commonPoints"`
	Missed       []string `json:"missed"` // longest first, at most maxMissed
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Word Hunt" }
func (game) Blurb() string { return "Find as many words as you can in a letter grid." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return info{Grid: p.rows, MinLength: MinLength, Words: len(p.common), Points: p.total()}, nil
}

// Move checks one word, or ends the game and reveals the words missed.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	if m.Finish {
		if m.Word != "" {
			return nil, games.Reject(games.CodeBadMove)
		}
		return p.finish(m.Found)
	}
	if len(m.Found) != 0 {
		return nil, games.Reject(games.CodeBadMove)
	}
	if !wellFormed(m.Word) {
		return nil, games.Reject(codeInvalidWord)
	}
	out := checked{Word: m.Word}
	if bonus, ok := p.bonus[m.Word]; ok {
		out.Valid, out.Points, out.Bonus = true, len(m.Word), bonus
	}
	return out, nil
}

func (p puzzle) finish(found []string) (any, error) {
	out := ending{Status: "finished", CommonWords: len(p.common), CommonPoints: p.total()}
	seen := map[string]bool{}
	commonPoints := 0
	for _, w := range found {
		bonus, ok := p.bonus[w]
		if !ok || seen[w] {
			return nil, games.Reject(codeInvalidFound)
		}
		seen[w] = true
		out.Words++
		out.Points += len(w)
		if !bonus {
			out.CommonFound++
			commonPoints += len(w)
		}
	}
	out.Percent = commonPoints * 100 / out.CommonPoints
	missed := []string{}
	for _, w := range p.common {
		if !seen[w] {
			missed = append(missed, w)
		}
	}
	slices.SortFunc(missed, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
	})
	out.Missed = missed[:min(len(missed), maxMissed)]
	return out, nil
}
