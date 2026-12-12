package fouratonce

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

var (
	answers = []string{"MERGE", "LLAMA", "PIZZA", "EMAIL"}
	sample  = json.RawMessage(`{"answers":["MERGE","LLAMA","PIZZA","EMAIL"]}`)
	misses  = []string{"EAGLE", "SPEED", "IVORY", "AALII", "STORY", "AGILE", "ABOUT", "ABOVE", "ACTOR"}
)

func play(guesses ...string) (reply, error) {
	body, _ := json.Marshal(move{Guesses: guesses})
	out, err := game{}.Move(sample, body)
	if err != nil {
		return reply{}, err
	}
	return out.(reply), nil
}

func TestBoardStopsOnceSolved(t *testing.T) {
	r, err := play("eagle", "MERGE", "LLAMA")
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != "playing" || r.Boards[0].SolvedOn != 2 || len(r.Boards[0].Results) != 2 ||
		r.Boards[1].SolvedOn != 3 || len(r.Boards[2].Results) != 3 || r.Boards[2].SolvedOn != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestNoLeakWhilePlaying(t *testing.T) {
	info, _ := game{}.Info(sample)
	r, err := play(misses[:8]...)
	if err != nil || r.Status != "playing" || r.Answers != nil {
		t.Fatalf("%+v %v", r, err)
	}
	for _, v := range []any{info, r} {
		b, _ := json.Marshal(v)
		for _, a := range answers {
			if strings.Contains(string(b), a) {
				t.Fatalf("leaked %s: %s", a, b)
			}
		}
	}
}

func TestWinAndLoss(t *testing.T) {
	r, err := play(answers...)
	if err != nil || r.Status != "won" || !slices.Equal(r.Answers, answers) {
		t.Fatalf("%+v %v", r, err)
	}
	// Solving the last board on the ninth guess wins.
	r, err = play(append(slices.Clone(misses[:5]), answers...)...)
	if err != nil || r.Status != "won" || r.Boards[3].SolvedOn != 9 {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = play(misses...)
	if err != nil || r.Status != "lost" || !slices.Equal(r.Answers, answers) {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestRejections(t *testing.T) {
	for name, tc := range map[string]struct {
		guesses []string
		code    string
	}{
		"none":      {nil, codeInvalidGuess},
		"short":     {[]string{"ABC"}, codeInvalidGuess},
		"digits":    {[]string{"ABC12"}, codeInvalidGuess},
		"not word":  {[]string{"ZZZZZ"}, codeNotInList},
		"repeat":    {[]string{"EAGLE", "eagle"}, codeRepeated},
		"after win": {append(slices.Clone(answers), "EAGLE"), codeOver},
		"too many":  {append(slices.Clone(misses), "MERGE"), codeInvalidGuess},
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
	for _, bad := range []string{
		`{}`,
		`{"answers":["MERGE","LLAMA","PIZZA"]}`,
		`{"answers":["MERGE","MERGE","PIZZA","EMAIL"]}`,
		`{"answers":["merge","LLAMA","PIZZA","EMAIL"]}`,
		`{"answers":["ZZZZZ","LLAMA","PIZZA","EMAIL"]}`,
	} {
		if (game{}).Validate(json.RawMessage(bad)) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

// Every shipped puzzle is valid, work-safe, winnable and does not repeat that
// day's Guess the Word answer.
func TestShippedPuzzles(t *testing.T) {
	fsys := os.DirFS("../../../puzzles/" + Name)
	names, err := fs.Glob(fsys, "*.json")
	if err != nil || len(names) < 365 {
		t.Fatalf("%d puzzles, %v", len(names), err)
	}
	for _, name := range names {
		raw, _ := fs.ReadFile(fsys, name)
		p, err := parse(raw)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var daily struct {
			Answer string `json:"answer"`
		}
		if b, err := os.ReadFile("../../../puzzles/guess-the-word/" + name); err == nil {
			if err := json.Unmarshal(b, &daily); err != nil {
				t.Errorf("guess-the-word %s: %v", name, err)
			}
		}
		for _, a := range p.Answers {
			if worksafe.Denied(a) || a == daily.Answer {
				t.Errorf("%s: %s is denylisted or today's Guess the Word answer", name, a)
			}
		}
		body, _ := json.Marshal(move{Guesses: p.Answers})
		out, err := game{}.Move(raw, body)
		if err != nil || out.(reply).Status != "won" {
			t.Errorf("%s: cannot be won: %v", name, err)
		}
	}
}
