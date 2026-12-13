// Package fixthegrid holds the rules for Fix the Grid: six five-letter words
// cross in a five by five grid with four gaps, the letters are scrambled, and
// the player swaps two tiles at a time, with fifteen swaps at most.
//
// A puzzle file holds both grids, five rows each with a space at every gap:
//
//	{"solution":["ABCDE","F G H",...],"scramble":[...]}
//
// Any grid of six answer words made from those letters counts as solved, not
// only the stored solution (its transpose always qualifies). Shipped puzzles
// are generated so that those two are the only such grids and the transpose is
// no closer, so the minimum shown to players is the true one.
package fixthegrid

import (
	"encoding/json"
	"errors"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

// Name is the slug.
const Name = "fix-the-grid"

const (
	// MaxSwaps is how many swaps the player gets.
	MaxSwaps = 15
	maxStars = 5
)

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidSwap = "invalid_swap"
	codeOver        = "game_over"
)

var errBad = errors.New("fixthegrid: bad puzzle file")

type puzzle struct {
	solution, scramble Grid
}

func parse(raw json.RawMessage) (puzzle, error) {
	var f struct {
		Solution []string `json:"solution"`
		Scramble []string `json:"scramble"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return puzzle{}, errBad
	}
	sol, ok1 := ParseGrid(f.Solution)
	scr, ok2 := ParseGrid(f.Scramble)
	if !ok1 || !ok2 || !sol.Solved() || scr.Solved() || !SameLetters(sol, scr) {
		return puzzle{}, errBad
	}
	return puzzle{solution: sol, scramble: scr}, nil
}

type info struct {
	Grid  []string `json:"grid"`
	Marks []string `json:"marks"`
	Swaps int      `json:"swaps"` // allowed
	Par   int      `json:"par"`   // fewest that fix it
}

type move struct {
	// Swaps is every swap so far, the new one last. A swap is two cell
	// numbers, 0 to 24 in reading order.
	Swaps [][]int `json:"swaps"`
}

type reply struct {
	Grid      []string `json:"grid"`
	Marks     []string `json:"marks"`
	SwapsLeft int      `json:"swapsLeft"`
	Status    string   `json:"status"` // playing, won, lost
	Stars     int      `json:"stars"`
	Solution  []string `json:"solution,omitempty"` // once the game is over
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Fix the Grid" }
func (game) Blurb() string { return "Swap letters to repair a broken crossword." }

func (game) Validate(raw json.RawMessage) error {
	p, err := parse(raw)
	if err == nil && MinSwaps(p.scramble, p.solution) > MaxSwaps {
		return errBad
	}
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return info{
		Grid:  p.scramble.Rows(),
		Marks: marks(p.scramble, p.solution),
		Swaps: MaxSwaps,
		Par:   MinSwaps(p.scramble, p.solution),
	}, nil
}

// Move replays the swaps from the scramble.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	if len(m.Swaps) == 0 {
		return nil, games.Reject(codeInvalidSwap)
	}
	if len(m.Swaps) > MaxSwaps {
		return nil, games.Reject(codeOver)
	}
	g, won := p.scramble, false
	for _, s := range m.Swaps {
		if won {
			return nil, games.Reject(codeOver)
		}
		if len(s) != 2 || !tile(s[0]) || !tile(s[1]) || g[s[0]] == g[s[1]] {
			return nil, games.Reject(codeInvalidSwap)
		}
		g[s[0]], g[s[1]] = g[s[1]], g[s[0]]
		won = g.Solved()
	}
	out := reply{Grid: g.Rows(), SwapsLeft: MaxSwaps - len(m.Swaps), Status: "playing"}
	target := p.solution
	switch {
	case won:
		// The grid reached may differ from the stored one; it is all right.
		target = g
		out.Status = "won"
		extra := len(m.Swaps) - MinSwaps(p.scramble, p.solution)
		out.Stars = max(0, min(maxStars, maxStars-extra))
	case out.SwapsLeft == 0:
		out.Status = "lost"
	}
	out.Marks = marks(g, target)
	if out.Status != "playing" {
		out.Solution = target.Rows()
	}
	return out, nil
}

func tile(i int) bool { return i >= 0 && i < cells && !Hole(i) }
