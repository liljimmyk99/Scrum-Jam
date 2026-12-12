package fixthegrid

import (
	"slices"
	"strings"
	"sync"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
)

const (
	side  = 5
	cells = side * side
)

// Grid is the board in reading order; the four gaps hold a space.
type Grid [cells]byte

// lines are the six words: three across, then three down.
var lines = [6][side]int{
	{0, 1, 2, 3, 4}, {10, 11, 12, 13, 14}, {20, 21, 22, 23, 24},
	{0, 5, 10, 15, 20}, {2, 7, 12, 17, 22}, {4, 9, 14, 19, 24},
}

// Hole reports whether cell i is one of the four gaps.
func Hole(i int) bool { return (i/side)%2 == 1 && (i%side)%2 == 1 }

// ParseGrid reads five strings of five characters: A-Z, a space at each gap.
func ParseGrid(rows []string) (Grid, bool) {
	var g Grid
	if len(rows) != side {
		return g, false
	}
	for r, row := range rows {
		if len(row) != side {
			return g, false
		}
		for c := 0; c < side; c++ {
			i, b := r*side+c, row[c]
			if Hole(i) != (b == ' ') || (b != ' ' && (b < 'A' || b > 'Z')) {
				return g, false
			}
			g[i] = b
		}
	}
	return g, true
}

// Rows is the inverse of ParseGrid.
func (g Grid) Rows() []string {
	out := make([]string, side)
	for r := range out {
		out[r] = string(g[r*side : (r+1)*side])
	}
	return out
}

// Words returns the six lines, across then down.
func (g Grid) Words() []string {
	out := make([]string, len(lines))
	for n, line := range lines {
		var b strings.Builder
		for _, i := range line {
			b.WriteByte(g[i])
		}
		out[n] = b.String()
	}
	return out
}

// Solved reports whether all six lines are answer words. Any such grid wins,
// not only the puzzle's own: its transpose, for one, always works too.
func (g Grid) Solved() bool {
	for _, w := range g.Words() {
		if !guesstheword.IsAnswer(w) {
			return false
		}
	}
	return true
}

// Transpose swaps the across and down words.
func (g Grid) Transpose() Grid {
	var t Grid
	for i := range g {
		t[(i%side)*side+i/side] = g[i]
	}
	return t
}

// SameLetters reports whether b is a rearrangement of a.
func SameLetters(a, b Grid) bool {
	slices.Sort(a[:])
	slices.Sort(b[:])
	return a == b
}

// Marks: 'g' right place, 'o' belongs elsewhere in this row or column, 'x'
// neither, ' ' gap. In each line the letters not already placed can each turn
// one wrong tile orange, taken in reading order, so duplicates are not
// over-counted within a line.
func marks(cur, sol Grid) []string {
	var m Grid
	for i := range m {
		switch {
		case Hole(i):
			m[i] = ' '
		case cur[i] == sol[i]:
			m[i] = 'g'
		default:
			m[i] = 'x'
		}
	}
	for _, line := range lines {
		var spare [26]int
		for _, i := range line {
			if cur[i] != sol[i] {
				spare[sol[i]-'A']++
			}
		}
		for _, i := range line {
			if cur[i] != sol[i] && spare[cur[i]-'A'] > 0 {
				spare[cur[i]-'A']--
				m[i] = 'o'
			}
		}
	}
	return m.Rows()
}

// MinSwaps is the fewest swaps that turn from into to; both must hold the
// same letters. Each misplaced tile is an edge from the letter it has to the
// letter its cell wants. A cycle of k edges takes k-1 swaps, so the answer is
// the edges minus the most cycles they split into. With repeated letters
// there is a choice of split, so it is searched.
func MinSwaps(from, to Grid) int {
	var e edges
	n := 0
	for i := range from {
		if from[i] != to[i] {
			e[from[i]-'A'][to[i]-'A']++
			n++
		}
	}
	// Taking every two-cycle first never loses a cycle.
	pairs := 0
	for a := 0; a < 26; a++ {
		for b := a + 1; b < 26; b++ {
			k := min(e[a][b], e[b][a])
			e[a][b] -= k
			e[b][a] -= k
			pairs += int(k)
		}
	}
	return n - pairs - maxCycles(&e, map[edges]int{})
}

type edges [26][26]uint8

// maxCycles splits a balanced set of edges into as many cycles as possible:
// some cycle holds the first edge, so try each simple one.
func maxCycles(e *edges, memo map[edges]int) int {
	start, next := -1, -1
find:
	for a := range e {
		for b := range e[a] {
			if e[a][b] > 0 {
				start, next = a, b
				break find
			}
		}
	}
	if start < 0 {
		return 0
	}
	if v, ok := memo[*e]; ok {
		return v
	}
	key := *e
	best := 0
	var seen [26]bool
	var walk func(at int)
	walk = func(at int) {
		if at == start {
			best = max(best, 1+maxCycles(e, memo))
			return
		}
		seen[at] = true
		for b := range e[at] {
			if e[at][b] > 0 && !seen[b] {
				e[at][b]--
				walk(b)
				e[at][b]++
			}
		}
		seen[at] = false
	}
	e[start][next]--
	walk(next)
	e[start][next]++
	memo[key] = best
	return best
}

type wordIndex struct {
	all     []string
	first   map[byte][]string
	pattern map[[3]byte][]string // by letters 1, 3 and 5
}

var index = sync.OnceValue(func() wordIndex {
	x := wordIndex{all: guesstheword.Answers(), first: map[byte][]string{}, pattern: map[[3]byte][]string{}}
	for _, w := range x.all {
		x.first[w[0]] = append(x.first[w[0]], w)
		k := [3]byte{w[0], w[2], w[4]}
		x.pattern[k] = append(x.pattern[k], w)
	}
	return x
})

// Solutions returns every grid of six answer words that uses exactly the
// letters of g, stopping after limit. The generator and tests use it to make
// sure the minimum shown to players is the real one.
func Solutions(g Grid, limit int) []Grid {
	x := index()
	var have [26]int
	for _, b := range g {
		if b != ' ' {
			have[b-'A']++
		}
	}
	var out []Grid
	var cur Grid
	for i := range cur {
		cur[i] = ' '
	}
	// place writes the cells of a word not already written, if the letters
	// are left, and returns how to undo it.
	place := func(n int, w string) (func(), bool) {
		var done [side]int
		k := 0
		undo := func() {
			for _, i := range done[:k] {
				have[cur[i]-'A']++
				cur[i] = ' '
			}
		}
		for p, i := range lines[n] {
			if cur[i] == w[p] {
				continue
			}
			if cur[i] != ' ' || have[w[p]-'A'] == 0 {
				undo()
				return nil, false
			}
			have[w[p]-'A']--
			cur[i] = w[p]
			done[k] = i
			k++
		}
		return undo, true
	}
	// Across top first, then the three down words, then the other two across.
	order := [6]int{0, 3, 4, 5, 1, 2}
	var fill func(step int)
	fill = func(step int) {
		if step == len(order) {
			out = append(out, cur)
			return
		}
		n := order[step]
		var choices []string
		switch {
		case step == 0:
			choices = x.all
		case n >= 3:
			choices = x.first[cur[lines[n][0]]]
		default:
			l := lines[n]
			choices = x.pattern[[3]byte{cur[l[0]], cur[l[2]], cur[l[4]]}]
		}
		for _, w := range choices {
			if len(out) >= limit {
				return
			}
			if undo, ok := place(n, w); ok {
				fill(step + 1)
				undo()
			}
		}
	}
	fill(0)
	return out
}
