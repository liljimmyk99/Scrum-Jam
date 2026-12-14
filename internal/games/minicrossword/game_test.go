package minicrossword

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
)

var sample = json.RawMessage(`{"rows":["#HUSH","VILLA","ENTER","AGREE","LEAP#"],
"across":{"1":"a1","5":"a5","6":"a6","7":"a7","8":"a8"},
"down":{"1":"d1","2":"d2","3":"d3","4":"d4","5":"d5"}}`)

var (
	solution = []string{"#HUSH", "VILLA", "ENTER", "AGREE", "LEAP#"}
	blank    = []string{"#....", ".....", ".....", ".....", "....#"}
)

func play(grid []string, giveUp bool) (reply, error) {
	body, _ := json.Marshal(move{Grid: grid, GiveUp: giveUp})
	out, err := game{}.Move(sample, body)
	if err != nil {
		return reply{}, err
	}
	return out.(reply), nil
}

func TestNumberingAndInfo(t *testing.T) {
	out, err := game{}.Info(sample)
	if err != nil {
		t.Fatal(err)
	}
	i := out.(info)
	if !slices.Equal(i.Rows, blank) {
		t.Fatalf("rows %v", i.Rows)
	}
	if got := i.Across[1]; got != (entry{Num: 5, Row: 1, Col: 0, Len: 5, Clue: "a5"}) {
		t.Fatalf("5 across %+v", got)
	}
	if got := i.Down[0]; got != (entry{Num: 1, Row: 0, Col: 1, Len: 5, Clue: "d1"}) {
		t.Fatalf("1 down %+v", got)
	}
}

func TestCheckMarksWrongSquaresAndSolvedEntries(t *testing.T) {
	grid := slices.Clone(blank)
	grid[0] = "#HUSH"
	grid[1] = "VXL.."
	r, err := play(grid, false)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != statusPlaying || !slices.Equal(r.Wrong, []int{6}) || r.Solution != nil {
		t.Fatalf("%+v", r)
	}
	if !slices.Equal(r.Solved.Across, []int{1}) || len(r.Solved.Down) != 0 {
		t.Fatalf("%+v", r.Solved)
	}
}

func TestSolvedAndGivenUp(t *testing.T) {
	for _, giveUp := range []bool{false, true} {
		r, err := play(solution, giveUp)
		if err != nil || r.Status != statusSolved || len(r.Wrong) != 0 || len(r.Solved.Down) != 5 || r.Solution == nil {
			t.Fatalf("%+v %v", r, err)
		}
	}
	r, err := play(blank, true)
	if err != nil || r.Status != statusGivenUp || !slices.Equal(r.Solution, solution) {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestNoLeakWhilePlaying(t *testing.T) {
	info, _ := game{}.Info(sample)
	nearly := slices.Clone(solution)
	nearly[4] = "LEA.#"
	nearly[0] = "#HUS."
	out, err := play(blank, false)
	if err != nil {
		t.Fatal(err)
	}
	almost, err := play(nearly, false)
	if err != nil || almost.Status != statusPlaying || almost.Solution != nil {
		t.Fatalf("%+v %v", almost, err)
	}
	for _, v := range []any{info, out, almost} {
		b, _ := json.Marshal(v)
		for _, row := range solution {
			if word := strings.Trim(row, "#"); strings.Contains(string(b), word) {
				t.Fatalf("leaked %s: %s", word, b)
			}
		}
	}
}

func TestRejections(t *testing.T) {
	with := func(r int, row string) []string {
		g := slices.Clone(blank)
		g[r] = row
		return g
	}
	for name, grid := range map[string][]string{
		"none":          nil,
		"short":         blank[:4],
		"long row":      with(1, "......"),
		"lower case":    with(1, "v...."),
		"moved black":   with(0, "....."),
		"extra black":   with(1, "#...."),
		"multibyte":     with(1, "é..."),
		"digit in cell": with(1, "1...."),
	} {
		_, err := play(grid, false)
		var r *games.Rejected
		if !errors.As(err, &r) || r.Code != codeInvalidGrid {
			t.Errorf("%s: %v", name, err)
		}
	}
	var r *games.Rejected
	if _, err := (game{}).Move(sample, []byte(`{"nope":1}`)); !errors.As(err, &r) || r.Code != games.CodeBadMove {
		t.Errorf("unknown field: %v", err)
	}
}

func TestValidate(t *testing.T) {
	s := string(sample)
	for name, bad := range map[string]string{
		"empty":        `{}`,
		"missing clue": strings.Replace(s, `"5":"a5",`, "", 1),
		"extra clue":   strings.Replace(s, `"5":"a5",`, `"5":"a5","9":"x",`, 1),
		"wrong number": strings.Replace(s, `"5":"a5",`, `"9":"a5",`, 1),
		"blank clue":   strings.Replace(s, `"a5"`, `" "`, 1),
		"lower case":   strings.Replace(s, "VILLA", "villa", 1),
		"lone square":  strings.Replace(s, `"#HUSH","VILLA"`, `".#HSH","#ILLA"`, 1),
	} {
		if (game{}).Validate(json.RawMessage(bad)) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// Every shipped puzzle has a clue for every entry, is work-safe, repeats no
// answer and can be solved.
func TestShippedPuzzles(t *testing.T) {
	fsys := os.DirFS("../../../puzzles/" + Name)
	names, err := fs.Glob(fsys, "*.json")
	if err != nil || len(names) < 30 {
		t.Fatalf("%d puzzles, %v", len(names), err)
	}
	usedOn := map[string]string{}
	for _, name := range names {
		raw, _ := fs.ReadFile(fsys, name)
		p, err := parse(raw)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		check := func(e entry, dr, dc int) {
			word := make([]byte, e.Len)
			for i := range word {
				word[i] = p.rows[e.Row+i*dr][e.Col+i*dc]
			}
			w := string(word)
			if e.Len < 3 {
				t.Errorf("%s: %s is shorter than three letters", name, w)
			}
			if worksafe.Denied(w) {
				t.Errorf("%s: %s is denylisted", name, w)
			}
			if other := usedOn[w]; other != "" {
				t.Errorf("%s: %s already used in %s", name, w, other)
			}
			usedOn[w] = name
			clue := strings.FieldsFunc(strings.ToUpper(e.Clue), func(r rune) bool { return r < 'A' || r > 'Z' })
			if slices.Contains(clue, w) {
				t.Errorf("%s: the clue %q gives away %s", name, e.Clue, w)
			}
			for _, part := range clue {
				if worksafe.Denied(part) {
					t.Errorf("%s: clue %q is denylisted", name, e.Clue)
				}
			}
		}
		for _, e := range p.across {
			check(e, 0, 1)
		}
		for _, e := range p.down {
			check(e, 1, 0)
		}
		body, _ := json.Marshal(move{Grid: p.rows})
		out, err := game{}.Move(raw, body)
		if err != nil || out.(reply).Status != statusSolved {
			t.Errorf("%s: cannot be solved: %v", name, err)
		}
	}
}

func TestWords(t *testing.T) {
	raw := json.RawMessage(`{"rows":["#OPTS","FLARE","LINEN","EVENT","WELD#"],"across":{"1":"a","5":"b","6":"c","7":"d","8":"e"},"down":{"1":"a","2":"b","3":"c","4":"d","5":"e"}}`)
	words, err := game{}.Words(raw)
	want := []string{"OPTS", "FLARE", "LINEN", "EVENT", "WELD", "OLIVE", "PANEL", "TREND", "SENT", "FLEW"}
	if err != nil || !slices.Equal(words, want) {
		t.Fatalf("got %v, %v", words, err)
	}
	if _, err := (game{}).Words(json.RawMessage(`{}`)); err == nil {
		t.Fatal("bad puzzle: expected error")
	}
	var _ games.Worded = game{}
}
