// Package findthetheme holds the rules for Find the Theme: a themed word
// search in a 6x6 letter grid. A word is traced through neighboring cells
// (including diagonals) without using a cell twice. There is no fail state;
// the game ends when every word is found or the players give up.
//
// A puzzle file has the theme, the grid rows and the hidden words:
//
//	{"theme":"On the call","grid":["SHAREM", ...],"words":["SHARE", ...]}
//
// Cells are numbered row by row from 0 (top left) to 35.
package findthetheme

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

// Name is the slug.
const Name = "find-the-theme"

const (
	size     = 6
	minWords = 3
	maxWords = 10
)

// The two actions that are not words.
const (
	actionHint   = "?"
	actionGiveUp = "!"
)

// Game states.
const (
	statusPlaying = "playing"
	statusWon     = "won"
	statusGaveUp  = "gave_up"
)

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidWord = "invalid_word"
	codeRepeated    = "already_found"
	codeNoHint      = "no_more_hints"
	codeOver        = "game_over"
)

var (
	rowRE  = regexp.MustCompile(`^[A-Z]{6}$`)
	wordRE = regexp.MustCompile(`^[A-Z]{3,12}$`)
	errBad = errors.New("findthetheme: bad puzzle file")
)

type puzzle struct {
	Theme string   `json:"theme"`
	Grid  []string `json:"grid"`
	Words []string `json:"words"`
	paths [][]int  // one per word
}

func parse(raw json.RawMessage) (puzzle, error) {
	var p puzzle
	if err := json.Unmarshal(raw, &p); err != nil {
		return puzzle{}, errBad
	}
	if strings.TrimSpace(p.Theme) == "" || len(p.Theme) > 60 || len(p.Grid) != size ||
		len(p.Words) < minWords || len(p.Words) > maxWords {
		return puzzle{}, errBad
	}
	for _, row := range p.Grid {
		if !rowRE.MatchString(row) {
			return puzzle{}, errBad
		}
	}
	seen := map[string]bool{}
	for _, w := range p.Words {
		if !wordRE.MatchString(w) || seen[w] {
			return puzzle{}, errBad
		}
		seen[w] = true
		found := paths(p.Grid, w, 1)
		if len(found) == 0 {
			return puzzle{}, errBad
		}
		p.paths = append(p.paths, found[0])
	}
	return p, nil
}

// paths returns up to limit ways to trace word in the grid.
func paths(grid []string, word string, limit int) [][]int {
	var out [][]int
	var used [size * size]bool
	path := make([]int, 0, len(word))
	var walk func(r, c int)
	walk = func(r, c int) {
		if len(out) >= limit || r < 0 || r >= size || c < 0 || c >= size ||
			used[r*size+c] || grid[r][c] != word[len(path)] {
			return
		}
		used[r*size+c] = true
		path = append(path, r*size+c)
		if len(path) == len(word) {
			out = append(out, append([]int(nil), path...))
		} else {
			for dr := -1; dr <= 1; dr++ {
				for dc := -1; dc <= 1; dc++ {
					walk(r+dr, c+dc)
				}
			}
		}
		path = path[:len(path)-1]
		used[r*size+c] = false
	}
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			walk(r, c)
		}
	}
	return out
}

type info struct {
	Theme   string   `json:"theme"`
	Grid    []string `json:"grid"`
	Lengths []int    `json:"lengths"` // letters in each word
}

type move struct {
	// Actions is everything so far, the new one last: a word, "?" for a hint
	// or "!" to give up.
	Actions []string `json:"actions"`
}

type word struct {
	Index int    `json:"index"`
	Word  string `json:"word"`
	Path  []int  `json:"path"`
}

type hint struct {
	Index int `json:"index"`
	Cell  int `json:"cell"` // where that word starts
}

type reply struct {
	Found     []word `json:"found"` // in the order found
	Hints     []hint `json:"hints"` // for words still unfound
	HintsUsed int    `json:"hintsUsed"`
	Miss      bool   `json:"miss"`               // the new word is not one of today's
	Status    string `json:"status"`             // playing, won, gave_up
	Revealed  []word `json:"revealed,omitempty"` // the unfound words, after giving up
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Find the Theme" }
func (game) Blurb() string { return "A word search where every answer shares a theme." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	out := info{Theme: p.Theme, Grid: p.Grid}
	for _, w := range p.Words {
		out.Lengths = append(out.Lengths, len(w))
	}
	return out, nil
}

// Move replays the actions from the start. Only the newest may be a word that
// misses, since the browser does not keep misses.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	// Every word found, every word hinted and one more.
	if len(m.Actions) == 0 || len(m.Actions) > 2*len(p.Words)+1 {
		return nil, games.Reject(games.CodeBadMove)
	}
	out := reply{Found: []word{}, Hints: []hint{}, Status: statusPlaying}
	found := make([]bool, len(p.Words))
	hinted := make([]bool, len(p.Words))
	var order []int // hinted words
	for i, a := range m.Actions {
		if out.Status != statusPlaying {
			return nil, games.Reject(codeOver)
		}
		switch a {
		case actionGiveUp:
			out.Status = statusGaveUp
		case actionHint:
			next := -1
			for j := range p.Words {
				if !found[j] && !hinted[j] {
					next = j
					break
				}
			}
			if next < 0 {
				return nil, games.Reject(codeNoHint)
			}
			hinted[next] = true
			order = append(order, next)
		default:
			if !wordRE.MatchString(a) {
				return nil, games.Reject(codeInvalidWord)
			}
			index := p.indexOf(a)
			switch {
			case index < 0 && i == len(m.Actions)-1:
				out.Miss = true
			case index < 0:
				return nil, games.Reject(codeInvalidWord)
			case found[index]:
				return nil, games.Reject(codeRepeated)
			default:
				found[index] = true
				out.Found = append(out.Found, p.word(index))
				if len(out.Found) == len(p.Words) {
					out.Status = statusWon
				}
			}
		}
	}
	out.HintsUsed = len(order)
	for _, j := range order {
		if !found[j] {
			out.Hints = append(out.Hints, hint{Index: j, Cell: p.paths[j][0]})
		}
	}
	if out.Status == statusGaveUp {
		for j := range p.Words {
			if !found[j] {
				out.Revealed = append(out.Revealed, p.word(j))
			}
		}
	}
	return out, nil
}

func (p puzzle) indexOf(w string) int {
	for i, have := range p.Words {
		if have == w {
			return i
		}
	}
	return -1
}

func (p puzzle) word(i int) word {
	return word{Index: i, Word: p.Words[i], Path: p.paths[i]}
}
