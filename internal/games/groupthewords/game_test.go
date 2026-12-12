package groupthewords

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
)

var sample = json.RawMessage(`{"groups":[
{"name":"Aset","words":["AA","AB","AC","AD"]},
{"name":"Bset","words":["BA","BB","BC","BD"]},
{"name":"Cset","words":["CA","CB","CC","CD"]},
{"name":"Dset","words":["DA","DB","DC","DD"]}]}`)

var (
	a    = `["AA","AB","AC","AD"]`
	b    = `["BA","BB","BC","BD"]`
	c    = `["CA","CB","CC","CD"]`
	d    = `["DA","DB","DC","DD"]`
	near = `["AA","AB","AC","BA"]`
)

func play(guesses ...string) (any, error) {
	return game{}.Move(sample, []byte(`{"guesses":[`+strings.Join(guesses, ",")+`]}`))
}

func TestCorrectWrongAndOneAway(t *testing.T) {
	out, err := play(near, a)
	if err != nil {
		t.Fatal(err)
	}
	r := out.(reply)
	if r.MistakesLeft != 3 || r.Status != "playing" || !r.Results[0].OneAway || r.Results[0].Group != -1 || r.Results[1].Group != 0 {
		t.Fatalf("%+v", r)
	}
	if len(r.Solved) != 1 || r.Solved[0].Name != "Aset" || r.Groups != nil {
		t.Fatalf("%+v", r)
	}
}

func TestNoLeakWhilePlaying(t *testing.T) {
	info, _ := game{}.Info(sample)
	out, err := play(near)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []any{info, out} {
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), "set") {
			t.Fatalf("leaked: %s", b)
		}
	}
}

func TestWinAndLoss(t *testing.T) {
	out, err := play(a, b, c, d)
	if err != nil || out.(reply).Status != "won" || len(out.(reply).Groups) != 4 {
		t.Fatalf("%+v %v", out, err)
	}
	out, err = play(near, `["AA","AB","BA","BB"]`, `["AA","BA","CA","DA"]`, `["AB","BB","CB","DB"]`)
	if err != nil || out.(reply).Status != "lost" || out.(reply).MistakesLeft != 0 || len(out.(reply).Groups) != 4 {
		t.Fatalf("%+v %v", out, err)
	}
}

func TestRejections(t *testing.T) {
	for name, tc := range map[string]struct {
		guesses []string
		code    string
	}{
		"none":         {nil, codeInvalidGuess},
		"too few":      {[]string{`["AA","AB","AC"]`}, codeInvalidGuess},
		"repeat word":  {[]string{`["AA","AA","AC","AD"]`}, codeInvalidGuess},
		"unknown word": {[]string{`["AA","AB","AC","ZZ"]`}, codeInvalidGuess},
		"solved word":  {[]string{a, `["AA","BA","BB","BC"]`}, codeInvalidGuess},
		"same guess":   {[]string{near, `["BA","AC","AB","AA"]`}, codeRepeated},
		"after end":    {[]string{a, b, c, d, a}, codeOver},
		"too many":     {[]string{a, b, c, d, a, b, c, d}, codeInvalidGuess},
	} {
		_, err := play(tc.guesses...)
		var r *games.Rejected
		if !errors.As(err, &r) || r.Code != tc.code {
			t.Errorf("%s: %v, want %s", name, err, tc.code)
		}
	}
	if _, err := (game{}).Move(sample, []byte(`{"nope":1}`)); err == nil {
		t.Error("unknown field accepted")
	}
}

func TestValidate(t *testing.T) {
	for _, bad := range []string{`{}`, `{"groups":[]}`, strings.Replace(string(sample), `"BA"`, `"AA"`, 1), strings.Replace(string(sample), `"BA"`, `"ba"`, 1)} {
		if (game{}).Validate(json.RawMessage(bad)) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

// Every shipped puzzle is valid, work-safe and can be won.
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
		var guesses []string
		for _, g := range p.Groups {
			for _, w := range g.Words {
				if worksafe.Denied(w) {
					t.Errorf("%s: %s is denylisted", name, w)
				}
			}
			j, _ := json.Marshal(g.Words)
			guesses = append(guesses, string(j))
		}
		out, err := game{}.Move(raw, []byte(`{"guesses":[`+strings.Join(guesses, ",")+`]}`))
		if err != nil || out.(reply).Status != "won" {
			t.Errorf("%s: cannot be won: %v", name, err)
		}
	}
}
