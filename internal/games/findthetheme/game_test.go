package findthetheme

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

var sample = json.RawMessage(`{"theme":"Sample","grid":[
"CATXXX","XXXDOG","XXXXXX","EMUXXX","XXXXXX","XXXXXX"],
"words":["CAT","DOG","EMU"]}`)

func play(actions ...string) (reply, error) {
	body, _ := json.Marshal(move{Actions: actions})
	out, err := game{}.Move(sample, body)
	if err != nil {
		return reply{}, err
	}
	return out.(reply), nil
}

func TestPaths(t *testing.T) {
	grid := []string{"ABXXXX", "XCXXXX", "XXXXXX", "XXXXXX", "XXXXXX", "XXXXXX"}
	if got := paths(grid, "ABC", 5); len(got) != 1 || !slices.Equal(got[0], []int{0, 1, 7}) {
		t.Fatalf("%v", got)
	}
	for _, w := range []string{"ABA", "ACD"} { // reuses a cell, or not there
		if got := paths(grid, w, 5); got != nil {
			t.Errorf("%s: %v", w, got)
		}
	}
}

func TestHintsFindsAndMisses(t *testing.T) {
	r, err := play("?", "DOG", "?", "BIRD")
	if err != nil {
		t.Fatal(err)
	}
	// The first hint is for CAT, the second skips the found DOG and hints EMU.
	want := []hint{{Index: 0, Cell: 0}, {Index: 2, Cell: 18}}
	if !r.Miss || r.Status != statusPlaying || r.HintsUsed != 2 || !slices.Equal(r.Hints, want) {
		t.Fatalf("%+v", r)
	}
	if len(r.Found) != 1 || r.Found[0].Word != "DOG" || !slices.Equal(r.Found[0].Path, []int{9, 10, 11}) {
		t.Fatalf("%+v", r.Found)
	}
	if r, err = play("?", "CAT"); err != nil || len(r.Hints) != 0 || r.HintsUsed != 1 || r.Miss {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestNoLeakWhilePlaying(t *testing.T) {
	i, err := game{}.Info(sample)
	if err != nil {
		t.Fatal(err)
	}
	r, err := play("CAT", "?", "NOPE")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []any{i, r} {
		b, _ := json.Marshal(v)
		for _, secret := range []string{`"DOG"`, `"EMU"`, "[9,10,11]", "[18,19,20]"} {
			if strings.Contains(string(b), secret) {
				t.Errorf("leaked %s: %s", secret, b)
			}
		}
	}
}

func TestWinAndGiveUp(t *testing.T) {
	r, err := play("CAT", "DOG", "EMU")
	if err != nil || r.Status != statusWon || r.Revealed != nil {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = play("DOG", "!")
	if err != nil || r.Status != statusGaveUp || len(r.Revealed) != 2 || r.Revealed[1].Word != "EMU" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestRejections(t *testing.T) {
	for name, tc := range map[string]struct {
		actions []string
		code    string
	}{
		"none":       {nil, games.CodeBadMove},
		"too many":   {slices.Repeat([]string{"?"}, 8), games.CodeBadMove},
		"lowercase":  {[]string{"cat"}, codeInvalidWord},
		"too short":  {[]string{"CA"}, codeInvalidWord},
		"old miss":   {[]string{"NOPE", "CAT"}, codeInvalidWord},
		"repeat":     {[]string{"CAT", "CAT"}, codeRepeated},
		"hints gone": {[]string{"?", "?", "?", "?"}, codeNoHint},
		"after end":  {[]string{"!", "CAT"}, codeOver},
		"after win":  {[]string{"CAT", "DOG", "EMU", "?"}, codeOver},
	} {
		_, err := play(tc.actions...)
		var r *games.Rejected
		if !errors.As(err, &r) || r.Code != tc.code {
			t.Errorf("%s: %v, want %s", name, err, tc.code)
		}
	}
	for _, body := range []string{`{"nope":1}`, `[]`, `{"actions":[1]}`, `{"actions":["CAT"]}{}`} {
		if _, err := (game{}).Move(sample, []byte(body)); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
}

func TestValidate(t *testing.T) {
	s := string(sample)
	for _, bad := range []string{
		`{}`,
		strings.Replace(s, `"Sample"`, `""`, 1),
		strings.Replace(s, `"CATXXX"`, `"CATXX"`, 1),
		strings.Replace(s, `"EMU"]`, `"CAT"]`, 1),
		strings.Replace(s, `"EMU"]`, `"OWL"]`, 1), // not in the grid
	} {
		if (game{}).Validate(json.RawMessage(bad)) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

// Every shipped puzzle is valid, work-safe and can be won. Each word has
// exactly one path, and no two words share a cell.
func TestShippedPuzzles(t *testing.T) {
	fsys := os.DirFS("../../../puzzles/" + Name)
	names, err := fs.Glob(fsys, "*.json")
	if err != nil || len(names) < 30 {
		t.Fatalf("%d puzzles, %v", len(names), err)
	}
	for _, name := range names {
		raw, _ := fs.ReadFile(fsys, name)
		p, err := parse(raw)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		used := map[int]bool{}
		for _, w := range p.Words {
			if worksafe.Denied(w) {
				t.Errorf("%s: %s is denylisted", name, w)
			}
			if strings.Contains(strings.ToUpper(p.Theme), w) {
				t.Errorf("%s: the theme gives away %s", name, w)
			}
			found := paths(p.Grid, w, 2)
			if len(found) != 1 {
				t.Errorf("%s: %s has more than one path", name, w)
			}
			for _, cell := range found[0] {
				if used[cell] {
					t.Errorf("%s: %s shares a cell", name, w)
				}
				used[cell] = true
			}
		}
		for _, bad := range worksafe.Words() {
			if paths(p.Grid, bad, 1) != nil {
				t.Errorf("%s: the grid spells a denylisted word (%s)", name, bad)
			}
		}
		body, _ := json.Marshal(move{Actions: p.Words})
		out, err := game{}.Move(raw, body)
		if err != nil || out.(reply).Status != statusWon {
			t.Errorf("%s: cannot be won: %v", name, err)
		}
	}
}
