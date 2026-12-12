package crackthebrackets

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
)

var sample = json.RawMessage(`{"text":"The [outer [inner=QQONE] clue=QQTWO|QQ-TOO] and [other=QQTHREE] end."}`)

func play(body string) (reply, error) {
	out, err := game{}.Move(sample, []byte(body))
	if err != nil {
		return reply{}, err
	}
	return out.(reply), nil
}

func TestInnermostFirst(t *testing.T) {
	// The outer clue is locked until the inner one is solved.
	r, err := play(`{"solved":[],"guess":"qqtwo"}`)
	if err != nil || r.Found != "" || r.Solved != 0 || r.Status != statusPlaying {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = play(`{"solved":[],"guess":" qq one "}`)
	if err != nil || r.Found != "QQONE" || r.Solved != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	// A variant is accepted and the first answer is shown.
	r, err = play(`{"solved":["QQONE"],"guess":"qqtoo"}`)
	if err != nil || r.Found != "QQTWO" || r.Solved != 2 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestNoLeakBeforeSolved(t *testing.T) {
	info, err := game{}.Info(sample)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(info)
	if strings.Contains(string(b), "QQ") {
		t.Fatalf("leaked: %s", b)
	}
	r, err := play(`{"solved":[],"guess":"nope"}`)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(r)
	if strings.Contains(string(b), "QQ") {
		t.Fatalf("leaked: %s", b)
	}
	r, err = play(`{"solved":[],"guess":"QQONE"}`)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(r)
	if strings.Contains(string(b), "QQTWO") || strings.Contains(string(b), "QQTHREE") {
		t.Fatalf("leaked: %s", b)
	}
}

func TestSolveAndGiveUp(t *testing.T) {
	r, err := play(`{"solved":["QQONE","QQTWO"],"guess":"QQTHREE"}`)
	if err != nil || r.Status != statusSolved || r.Solved != 3 || len(r.Answers) != 3 || r.Answers[1].Clue != "outer QQONE clue" {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = play(`{"solved":["QQTHREE"],"giveUp":true}`)
	if err != nil || r.Status != statusGaveUp || r.Solved != 1 || len(r.Answers) != 3 {
		t.Fatalf("%+v %v", r, err)
	}
	if r.Answers[0].Solved || !r.Answers[2].Solved {
		t.Fatalf("%+v", r.Answers)
	}
}

func TestRejections(t *testing.T) {
	for body, code := range map[string]string{
		`{"solved":["QQTWO"],"guess":"x"}`:                        codeInvalidHistory,
		`{"solved":["QQONE","QQONE"],"guess":"x"}`:                codeInvalidHistory,
		`{"solved":["a","b","c","d"],"guess":"x"}`:                codeInvalidHistory,
		`{"solved":["QQONE","QQTWO","QQTHREE"],"giveUp":true}`:    codeOver,
		`{"solved":[],"guess":" - "}`:                             codeInvalidGuess,
		`{"solved":[]}`:                                           codeInvalidGuess,
		`{"solved":[],"guess":"` + strings.Repeat("a", 41) + `"}`: codeInvalidGuess,
		`{"solved":[],"guess":"x","giveUp":true}`:                 games.CodeBadMove,
		`{"nope":1}`: games.CodeBadMove,
	} {
		_, err := play(body)
		var r *games.Rejected
		if !errors.As(err, &r) || r.Code != code {
			t.Errorf("%s: %v, want %s", body, err, code)
		}
	}
}

func TestValidate(t *testing.T) {
	if err := (game{}).Validate(sample); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"empty":       "",
		"no nesting":  "[a=X] [b=Y]",
		"one clue":    "[a=X]",
		"unclosed":    "[a [b=X]=Y",
		"stray close": "[a [b=X]=Y] ]",
		"stray equal": "a = [a [b=X]=Y]",
		"no answer":   "[a [b=]=Y]",
		"no text":     "[[b=X]=Y] [=Z]",
		"lower case":  "[a [b=x]=Y]",
		"ambiguous":   "[a [b=X]=Y] [c=X]",
		"too deep":    "[a [b [c [d [e=A]=B]=C]=D]=E]",
	} {
		raw, _ := json.Marshal(map[string]string{"text": text})
		if (game{}).Validate(raw) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

var wordRE = regexp.MustCompile(`[A-Za-z0-9]+`)

// Every shipped puzzle is valid, work-safe, gives no answer away in its own
// text and can be solved.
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
		var words []string
		var literal func([]part)
		literal = func(parts []part) {
			for _, x := range parts {
				if x.clue != nil {
					literal(x.clue.parts)
					continue
				}
				for _, w := range wordRE.FindAllString(x.text, -1) {
					words = append(words, strings.ToUpper(w))
				}
			}
		}
		literal(p.root)
		for _, w := range words {
			if worksafe.Denied(w) {
				t.Errorf("%s: %s is denylisted", name, w)
			}
			for _, c := range p.clues {
				if c.matches(w) {
					t.Errorf("%s: answer %s is written in the text", name, w)
				}
			}
		}
		solved := []string{}
		// Clue ids are post-order, so solving in id order is always legal.
		for i, c := range p.clues {
			for _, a := range c.answers {
				if worksafe.Denied(a) {
					t.Errorf("%s: %s is denylisted", name, a)
				}
			}
			body, _ := json.Marshal(move{Solved: solved, Guess: c.answers[0]})
			out, err := game{}.Move(raw, body)
			if err != nil || out.(reply).Solved != i+1 {
				t.Errorf("%s: clue %d cannot be solved: %v", name, i, err)
				break
			}
			solved = append(solved, c.answers[0])
		}
	}
}
