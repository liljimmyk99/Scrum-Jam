package fixthegrid

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
)

// shipped returns every puzzle file.
func shipped(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	fsys := os.DirFS("../../../puzzles/" + Name)
	names, err := fs.Glob(fsys, "*.json")
	if err != nil || len(names) < 365 {
		t.Fatalf("%d puzzles, %v", len(names), err)
	}
	out := map[string]json.RawMessage{}
	for _, n := range names {
		out[n], _ = fs.ReadFile(fsys, n)
	}
	return out
}

func launch(t *testing.T) (json.RawMessage, puzzle) {
	t.Helper()
	raw := shipped(t)["2026-12-11.json"]
	p, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return raw, p
}

// solve is a shortest list of swaps from the scramble to the solution.
func solve(p puzzle) [][]int {
	g := p.scramble
	var out [][]int
	for left := MinSwaps(g, p.solution); left > 0; left-- {
	search:
		for i := range g {
			for j := range g {
				// Only swaps that put a tile right are worth trying.
				if Hole(i) || Hole(j) || g[i] == p.solution[i] || g[j] != p.solution[i] || g[j] == p.solution[j] {
					continue
				}
				n := g
				n[i], n[j] = n[j], n[i]
				if MinSwaps(n, p.solution) == left-1 {
					g = n
					out = append(out, []int{i, j})
					break search
				}
			}
		}
	}
	return out
}

func play(raw json.RawMessage, swaps [][]int) (reply, error) {
	body, _ := json.Marshal(move{Swaps: swaps})
	out, err := game{}.Move(raw, body)
	if err != nil {
		return reply{}, err
	}
	return out.(reply), nil
}

// wasted is n swaps that leave the scramble as it was (n even).
func wasted(p puzzle, n int) [][]int {
	j := 1
	for p.scramble[j] == p.scramble[0] {
		j++
		for Hole(j) {
			j++
		}
	}
	var out [][]int
	for range n {
		out = append(out, []int{0, j})
	}
	return out
}

func TestWinWithTheMinimum(t *testing.T) {
	raw, p := launch(t)
	swaps := solve(p)
	mid, err := play(raw, swaps[:len(swaps)-1])
	if err != nil || mid.Status != "playing" || mid.Solution != nil {
		t.Fatalf("%+v %v", mid, err)
	}
	r, err := play(raw, swaps)
	if err != nil || r.Status != "won" || r.Stars != 5 || r.SwapsLeft != MaxSwaps-len(swaps) {
		t.Fatalf("%+v %v", r, err)
	}
	if !slices.Equal(r.Solution, p.solution.Rows()) || strings.ContainsAny(strings.Join(r.Marks, ""), "ox") {
		t.Fatalf("%+v", r)
	}
}

func TestAnotherValidGridWins(t *testing.T) {
	raw, p := launch(t)
	p.solution = p.solution.Transpose()
	swaps := solve(p)
	if len(swaps) > MaxSwaps {
		t.Skip("transpose out of reach")
	}
	r, err := play(raw, swaps)
	if err != nil || r.Status != "won" || !slices.Equal(r.Solution, p.solution.Rows()) {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestOutOfSwaps(t *testing.T) {
	raw, p := launch(t)
	r, err := play(raw, wasted(p, MaxSwaps))
	if err != nil || r.Status != "lost" || r.SwapsLeft != 0 || r.Stars != 0 || !slices.Equal(r.Solution, p.solution.Rows()) {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestNoLeakWhilePlaying(t *testing.T) {
	raw, p := launch(t)
	in, err := game{}.Info(raw)
	if err != nil {
		t.Fatal(err)
	}
	r, err := play(raw, wasted(p, MaxSwaps-1))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []any{in, r} {
		b, _ := json.Marshal(v)
		s := string(b)
		if strings.Contains(s, "solution") {
			t.Fatalf("leaked: %s", s)
		}
		for _, row := range []int{0, 2, 4} {
			if w := p.solution.Rows()[row]; strings.Contains(s, w) {
				t.Fatalf("leaked %s: %s", w, s)
			}
		}
	}
}

func TestRejections(t *testing.T) {
	raw, p := launch(t)
	win := solve(p)
	same := []int{}
	for i := range p.scramble {
		for j := i + 1; j < cells; j++ {
			if !Hole(i) && !Hole(j) && p.scramble[i] == p.scramble[j] && len(same) == 0 {
				same = []int{i, j}
			}
		}
	}
	for name, tc := range map[string]struct {
		swaps [][]int
		code  string
	}{
		"none":         {nil, codeInvalidSwap},
		"one cell":     {[][]int{{0}}, codeInvalidSwap},
		"three cells":  {[][]int{{0, 1, 2}}, codeInvalidSwap},
		"gap":          {[][]int{{0, 6}}, codeInvalidSwap},
		"negative":     {[][]int{{-1, 0}}, codeInvalidSwap},
		"too high":     {[][]int{{0, 25}}, codeInvalidSwap},
		"itself":       {[][]int{{0, 0}}, codeInvalidSwap},
		"after win":    {append(slices.Clone(win), win[0]), codeOver},
		"too many":     {wasted(p, MaxSwaps+1), codeOver},
		"same letters": {[][]int{same}, codeInvalidSwap},
	} {
		if name == "same letters" && len(same) == 0 {
			continue
		}
		_, err := play(raw, tc.swaps)
		var r *games.Rejected
		if !errors.As(err, &r) || r.Code != tc.code {
			t.Errorf("%s: %v, want %s", name, err, tc.code)
		}
	}
	if _, err := (game{}).Move(raw, []byte(`{"nope":1}`)); err == nil {
		t.Error("unknown field accepted")
	}
}

func rows(s string) Grid {
	g, ok := ParseGrid(strings.Split(s, "/"))
	if !ok {
		panic(s)
	}
	return g
}

func TestMarksCountDuplicates(t *testing.T) {
	sol := rows("ABCDE/F G H/IJKLM/N O P/QRSTU")
	// Two extra Bs in the top row: only the one the row is missing is orange.
	cur := rows("BXBXE/F G H/IJKLM/N O P/QRSTU")
	if got := marks(cur, sol)[0]; got != "oxxxg" {
		t.Fatalf("%q", got)
	}
	// Orange through the column alone.
	cur = rows("FBCDE/A G H/IJKLM/N O P/QRSTU")
	m := marks(cur, sol)
	if m[0] != "ogggg" || m[1] != "o g g" {
		t.Fatalf("%q", m)
	}
}

// brute is a breadth-first search over swaps of the given cells.
func brute(from, to Grid, within []int) int {
	seen := map[Grid]bool{from: true}
	level := []Grid{from}
	for d := 0; ; d++ {
		var next []Grid
		for _, g := range level {
			if g == to {
				return d
			}
			for a, i := range within {
				for _, j := range within[a+1:] {
					n := g
					n[i], n[j] = n[j], n[i]
					if !seen[n] {
						seen[n] = true
						next = append(next, n)
					}
				}
			}
		}
		level = next
	}
}

func TestMinSwapsAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		var to Grid
		var used []int
		for i := range to {
			to[i] = ' '
			if !Hole(i) {
				to[i] = byte('A' + r.IntN(4)) // many duplicates
				used = append(used, i)
			}
		}
		r.Shuffle(len(used), func(a, b int) { used[a], used[b] = used[b], used[a] })
		from := to
		part := used[:7]
		for k := len(part) - 1; k > 0; k-- {
			j := r.IntN(k + 1)
			from[part[k]], from[part[j]] = from[part[j]], from[part[k]]
		}
		if got, want := MinSwaps(from, to), brute(from, to, part); got != want {
			t.Fatalf("%q -> %q: %d, want %d", from.Rows(), to.Rows(), got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	raw, p := launch(t)
	sol, scr := strings.Join(p.solution.Rows(), `","`), strings.Join(p.scramble.Rows(), `","`)
	bad := []string{
		`{}`,
		`{"solution":["` + sol + `"],"scramble":["` + sol + `"]}`,
		`{"solution":["` + scr + `"],"scramble":["` + sol + `"]}`,
		strings.Replace(string(raw), `"scramble":["`, `"scramble":["Z`, 1),
	}
	for _, b := range bad {
		if (game{}).Validate(json.RawMessage(b)) == nil {
			t.Errorf("accepted %s", b)
		}
	}
}

// Every shipped puzzle is valid, work-safe, needs 8 to 11 swaps and can be won
// in that many; the only grids its letters make are the solution and its
// transpose, which is no closer.
func TestShippedPuzzles(t *testing.T) {
	for name, raw := range shipped(t) {
		p, err := parse(raw)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, w := range append(p.solution.Words(), p.scramble.Words()...) {
			if worksafe.Denied(w) {
				t.Errorf("%s: %s is denylisted", name, w)
			}
		}
		par := MinSwaps(p.scramble, p.solution)
		if par < 8 || par > 11 {
			t.Errorf("%s: par %d", name, par)
		}
		if MinSwaps(p.scramble, p.solution.Transpose()) < par {
			t.Errorf("%s: the transpose is closer", name)
		}
		for _, g := range Solutions(p.scramble, 3) {
			if g != p.solution && g != p.solution.Transpose() {
				t.Errorf("%s: another solution %q", name, g.Rows())
			}
		}
		if r, err := play(raw, solve(p)); err != nil || r.Status != "won" {
			t.Errorf("%s: cannot be won: %v", name, err)
		}
	}
}
