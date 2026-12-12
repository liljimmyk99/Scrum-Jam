package guesstheequation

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

var sample = json.RawMessage(`{"equation":"6*9-7=47"}`)

func play(guesses ...string) (reply, error) {
	body, _ := json.Marshal(move{Guesses: guesses})
	out, err := game{}.Move(sample, body)
	if err != nil {
		return reply{}, err
	}
	return out.(reply), nil
}

func TestCheck(t *testing.T) {
	for s, want := range map[string]bool{
		"12+35=47":  true,
		"6*9-7=47":  true,
		"2+3*4=14":  true, // precedence
		"2+3*4=20":  false,
		"3-9+8=02":  false, // leading zero on the right
		"07+40=47":  false, // leading zero on the left
		"3-9+10=4":  true,  // negative on the way is fine
		"7/2*4=14":  true,  // exact fractions
		"9/2+1=05":  false,
		"10/4*2=5":  true,
		"9/0+1=10":  false,
		"0*123=00":  false,
		"100+0=100": false, // too long
		"10+0=010":  false,
		"12345=67":  false, // no operator
		"1+2=3=45":  false,
		"12=12+00":  false,
		"-1+10=09":  false,
		"-5+15=10":  false, // no signs
		"1++2=003":  false,
		"12+35=48":  false,
		"12+35==4":  false,
		"12 +35=4":  false,
		"12+35=4x":  false,
	} {
		if got := Check(s); got != want {
			t.Errorf("Check(%q) = %v", s, got)
		}
	}
}

func TestScoreDuplicates(t *testing.T) {
	// c correct, p present, a absent. The answer has one 1 and one 2: extra
	// copies in the guess are absent, and an exact match beats an earlier copy.
	for _, tc := range []struct{ answer, guess, want string }{
		{"12+35=47", "31+11=42", "ppcaaccp"},
		{"12+35=47", "22+25=47", "acca" + "cccc"},
		{"11+22=33", "22+11=33", "ppcppccc"},
	} {
		var got strings.Builder
		for _, r := range score(tc.answer, tc.guess) {
			got.WriteByte(r[0])
		}
		if got.String() != tc.want {
			t.Errorf("score(%s, %s) = %s, want %s", tc.answer, tc.guess, got.String(), tc.want)
		}
	}
}

func TestPlayAndNoLeak(t *testing.T) {
	info, err := game{}.Info(sample)
	if err != nil {
		t.Fatal(err)
	}
	out, err := play("12+35=47")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []any{info, out} {
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), "6*9") || strings.Contains(string(b), "answer") {
			t.Fatalf("leaked: %s", b)
		}
	}
	want := []string{absent, absent, absent, absent, absent, correct, correct, correct}
	if out.Status != "playing" || !slices.Equal(out.Results[0], want) {
		t.Fatalf("%+v", out)
	}
}

var misses = []string{"12+35=47", "10+35=45", "10+36=46", "10+37=47", "10+38=48", "10+39=49"}

func TestWinAndLoss(t *testing.T) {
	out, err := play("12+35=47", "6*9-7=47")
	if err != nil || out.Status != "won" || out.Answer != "6*9-7=47" {
		t.Fatalf("%+v %v", out, err)
	}
	out, err = play(misses[:5]...)
	if err != nil || out.Status != "playing" || out.Answer != "" {
		t.Fatalf("%+v %v", out, err)
	}
	out, err = play(misses...)
	if err != nil || out.Status != "lost" || out.Answer != "6*9-7=47" {
		t.Fatalf("%+v %v", out, err)
	}
}

func TestRejections(t *testing.T) {
	for name, tc := range map[string]struct {
		guesses []string
		code    string
	}{
		"none":      {nil, codeInvalidGuess},
		"short":     {[]string{"1+1=2"}, codeInvalidGuess},
		"bad char":  {[]string{"12+35=4x"}, codeInvalidGuess},
		"untrue":    {[]string{"12+35=48"}, codeNotEquation},
		"repeat":    {[]string{"12+35=47", "12+35=47"}, codeRepeated},
		"after end": {[]string{"6*9-7=47", "12+35=47"}, codeOver},
		"too many":  {append(slices.Clone(misses), "10+40=50"), codeInvalidGuess},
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
	for _, bad := range []string{`{}`, `{"equation":""}`, `{"equation":"12+35=48"}`, `{"equation":"1+1=2"}`} {
		if (game{}).Validate(json.RawMessage(bad)) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

// Every shipped puzzle is valid, can be won, and none repeats.
func TestShippedPuzzles(t *testing.T) {
	fsys := os.DirFS("../../../puzzles/" + Name)
	names, err := fs.Glob(fsys, "*.json")
	if err != nil || len(names) < 365 {
		t.Fatalf("%d puzzles, %v", len(names), err)
	}
	seen := map[string]bool{}
	for _, name := range names {
		raw, _ := fs.ReadFile(fsys, name)
		p, err := parse(raw)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if seen[p.Equation] || worksafe.Denied(p.Equation) {
			t.Errorf("%s: repeated or denylisted %s", name, p.Equation)
		}
		seen[p.Equation] = true
		body, _ := json.Marshal(move{Guesses: []string{p.Equation}})
		out, err := game{}.Move(raw, body)
		if err != nil || out.(reply).Status != "won" {
			t.Errorf("%s: cannot be won: %v", name, err)
		}
	}
}
