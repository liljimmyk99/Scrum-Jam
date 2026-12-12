package wordhunt

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

const fixture = `{"grid":["STAN","PRID","LANE","KEYS"],"words":"STAND PLAN LANE KEYS RAIN TRAIN","bonus":"NAIR"}`

func play(t *testing.T, body string) (any, error) {
	t.Helper()
	return game{}.Move(json.RawMessage(fixture), []byte(body))
}

func TestTraceable(t *testing.T) {
	var g Grid
	copy(g[:], "STANPRIDLANEKEYS")
	for _, w := range []string{"STAND", "TRAIN", "KEYS"} {
		if !g.Traceable(w) {
			t.Errorf("%s should be on the grid", w)
		}
	}
	// SS needs the same tile twice; SA does not touch.
	for _, w := range []string{"", "SS", "SA", "ZOO", "STANDS"} {
		if g.Traceable(w) {
			t.Errorf("%s should not be on the grid", w)
		}
	}
	if Adjacent(3, 4) || !Adjacent(0, 5) {
		t.Error("adjacency wraps or misses a diagonal")
	}
}

func TestInfoHasNoWords(t *testing.T) {
	v, err := game{}.Info(json.RawMessage(fixture))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(v)
	for _, w := range []string{"STAND", "PLAN\"", "TRAIN", "NAIR"} {
		if strings.Contains(string(b), w) {
			t.Errorf("info leaks %s: %s", w, b)
		}
	}
	if got := v.(info); got.Words != 6 || got.Points != 26 {
		t.Errorf("counts %+v", got)
	}
}

func TestCheckWord(t *testing.T) {
	for body, want := range map[string]checked{
		`{"word":"STAND"}`: {Word: "STAND", Valid: true, Points: 5},
		`{"word":"NAIR"}`:  {Word: "NAIR", Valid: true, Points: 4, Bonus: true},
		`{"word":"ZZZZ"}`:  {Word: "ZZZZ"},
	} {
		got, err := play(t, body)
		if err != nil || got != want {
			t.Errorf("%s: %+v, %v", body, got, err)
		}
	}
}

func TestFinish(t *testing.T) {
	got, err := play(t, `{"finish":true,"found":["STAND","NAIR","LANE"]}`)
	if err != nil {
		t.Fatal(err)
	}
	e := got.(ending)
	if e.Words != 3 || e.Points != 13 || e.CommonFound != 2 || e.Percent != 9*100/26 {
		t.Errorf("%+v", e)
	}
	if strings.Join(e.Missed, " ") != "TRAIN KEYS PLAN RAIN" {
		t.Errorf("missed %v", e.Missed)
	}
	got, err = play(t, `{"finish":true}`)
	if err != nil || got.(ending).Percent != 0 || len(got.(ending).Missed) != 6 {
		t.Errorf("empty finish: %+v, %v", got, err)
	}
}

func TestBadMoves(t *testing.T) {
	for body, code := range map[string]string{
		`[]`:                               games.CodeBadMove,
		`{"word":"STAND","x":1}`:           games.CodeBadMove,
		`{"word":"STAND","found":["A"]}`:   games.CodeBadMove,
		`{"finish":true,"word":"PLAN"}`:    games.CodeBadMove,
		`{}`:                               codeInvalidWord,
		`{"word":"ATE"}`:                   codeInvalidWord,
		`{"word":"stand"}`:                 codeInvalidWord,
		`{"finish":true,"found":["ZZZZ"]}`: codeInvalidFound,
		`{"finish":true,"found":["PLAN","PLAN"]}`: codeInvalidFound,
	} {
		_, err := play(t, body)
		var r *games.Rejected
		if !errors.As(err, &r) || r.Code != code {
			t.Errorf("%s: %v, want %s", body, err, code)
		}
	}
}

func TestBadFiles(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"grid":["STAN","PRID","LANE"],"words":"PLAN"}`,
		`{"grid":["STAN","PRID","LANE","KEY1"],"words":"PLAN"}`,
		`{"grid":["STAN","PRID","LANE","KEYS"],"words":""}`,
		`{"grid":["STAN","PRID","LANE","KEYS"],"words":"ZEBRA"}`,
		`{"grid":["STAN","PRID","LANE","KEYS"],"words":"PLAN","bonus":"PLAN"}`,
	} {
		if err := (game{}).Validate(json.RawMessage(raw)); err == nil {
			t.Errorf("%s: want error", raw)
		}
	}
}

// Every shipped puzzle parses (every word is on the grid and allowed), has a
// fair number of words and a long one, and any found list fits a move.
func TestShippedPuzzles(t *testing.T) {
	dir := os.DirFS("../../../puzzles/" + Name)
	names, err := fs.Glob(dir, "*.json")
	if err != nil || len(names) < 365 {
		t.Fatalf("%d puzzles, %v", len(names), err)
	}
	total := 0
	for _, name := range names {
		raw, err := fs.ReadFile(dir, name)
		if err != nil {
			t.Fatal(err)
		}
		total += len(raw)
		p, err := parse(raw)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		long := 0
		all := []string{}
		for w, bonus := range p.bonus {
			all = append(all, w)
			if !bonus && len(w) >= 7 {
				long++
			}
		}
		if len(p.common) < 30 || len(p.common) > 120 || long == 0 {
			t.Errorf("%s: %d words, %d long", name, len(p.common), long)
		}
		body, _ := json.Marshal(move{Finish: true, Found: all})
		if len(body) > 4<<10 {
			t.Errorf("%s: finishing with everything takes %d bytes", name, len(body))
		}
	}
	if total > 2<<20 {
		t.Errorf("puzzles take %d bytes", total)
	}
}
