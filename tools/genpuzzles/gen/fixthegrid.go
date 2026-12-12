package gen

import (
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/fixthegrid"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
)

// Fixed PCG seed word for Fix the Grid; the other is the day. Changing it
// changes every future puzzle.
const gridSeed = 0x7a1f3c9e5b2d8641

// FixTheGrid builds a grid of six answer words and scrambles it, both from a
// PCG generator seeded with the day, so a date always gets the same puzzle.
type FixTheGrid struct{}

func init() { register(FixTheGrid{}) }

func (FixTheGrid) Name() string { return fixthegrid.Name }

func (FixTheGrid) Puzzle(day int, _ time.Time) (any, error) {
	r := rand.New(rand.NewPCG(gridSeed, uint64(int64(day))))
	var words []string
	for _, w := range guesstheword.Answers() {
		if !worksafe.Denied(w) {
			words = append(words, w)
		}
	}
	for range 2000 {
		sol, ok := fillGrid(r, words)
		if !ok {
			continue
		}
		scr, ok := scrambleGrid(r, sol)
		if !ok {
			continue
		}
		t := sol.Transpose()
		others := slices.ContainsFunc(fixthegrid.Solutions(scr, 3), func(g fixthegrid.Grid) bool {
			return g != sol && g != t
		})
		if others || fixthegrid.MinSwaps(scr, t) < fixthegrid.MinSwaps(scr, sol) {
			continue
		}
		return struct {
			Solution []string `json:"solution"`
			Scramble []string `json:"scramble"`
		}{sol.Rows(), scr.Rows()}, nil
	}
	return nil, errors.New("fix-the-grid: no puzzle found")
}

// fillGrid picks a top word, three down words from its letters, then two
// across words that fit them. All six differ.
func fillGrid(r *rand.Rand, words []string) (fixthegrid.Grid, bool) {
	var none fixthegrid.Grid
	pick := func(fits func(string) bool, used []string) (string, bool) {
		var c []string
		for _, w := range words {
			if fits(w) && !slices.Contains(used, w) {
				c = append(c, w)
			}
		}
		if len(c) == 0 {
			return "", false
		}
		return c[r.IntN(len(c))], true
	}
	top := words[r.IntN(len(words))]
	used := []string{top}
	var down [3]string
	for i := range down {
		w, ok := pick(func(w string) bool { return w[0] == top[2*i] }, used)
		if !ok {
			return none, false
		}
		down[i] = w
		used = append(used, w)
	}
	rows := []string{top, "", "", "", ""}
	for _, n := range []int{2, 4} {
		w, ok := pick(func(w string) bool {
			return w[0] == down[0][n] && w[2] == down[1][n] && w[4] == down[2][n]
		}, used)
		if !ok {
			return none, false
		}
		rows[n] = w
		used = append(used, w)
	}
	for _, n := range []int{1, 3} {
		rows[n] = string([]byte{down[0][n], ' ', down[1][n], ' ', down[2][n]})
	}
	return fixthegrid.ParseGrid(rows)
}

// scrambleGrid makes random swaps until the grid needs 8 to 11 to undo, keeps
// at least four tiles in place and spells nothing on the denylist.
func scrambleGrid(r *rand.Rand, sol fixthegrid.Grid) (fixthegrid.Grid, bool) {
	var tiles []int
	for i := range sol {
		if !fixthegrid.Hole(i) {
			tiles = append(tiles, i)
		}
	}
	for range 50 {
		g := sol
		for range 10 + r.IntN(3) {
			i, j := tiles[r.IntN(len(tiles))], tiles[r.IntN(len(tiles))]
			g[i], g[j] = g[j], g[i]
		}
		placed := 0
		for _, i := range tiles {
			if g[i] == sol[i] {
				placed++
			}
		}
		par := fixthegrid.MinSwaps(g, sol)
		if par < 8 || par > 11 || placed < 4 || slices.ContainsFunc(g.Words(), worksafe.Denied) || g.Solved() {
			continue
		}
		return g, true
	}
	return sol, false
}
