package guessbymeaning

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordvec"
)

var sample = json.RawMessage(`{"answer":"ocean"}`)

func play(t *testing.T, raw json.RawMessage, body string) reply {
	t.Helper()
	out, err := game{}.Move(raw, []byte(body))
	if err != nil {
		t.Fatalf("%s: %v", body, err)
	}
	return out.(reply)
}

func scoreOf(t *testing.T, answer, guess string) int {
	t.Helper()
	return play(t, json.RawMessage(`{"answer":"`+answer+`"}`), `{"guess":"`+guess+`"}`).Score
}

func TestScoresFollowMeaning(t *testing.T) {
	for _, tc := range []struct{ answer, hot, warm, cold string }{
		{"ocean", "sea", "island", "lawyer"},
		{"guitar", "piano", "concert", "tax"},
		{"doctor", "nurse", "medicine", "bridge"},
		{"winter", "summer", "cold", "keyboard"},
		{"coffee", "tea", "breakfast", "senator"},
		{"castle", "fortress", "stone", "software"},
	} {
		hot, warm, cold := scoreOf(t, tc.answer, tc.hot), scoreOf(t, tc.answer, tc.warm), scoreOf(t, tc.answer, tc.cold)
		t.Logf("%s: %s %d, %s %d, %s %d", tc.answer, tc.hot, hot, tc.warm, warm, tc.cold, cold)
		if hot < 75 || warm < 40 || cold >= 25 || hot <= warm {
			t.Errorf("%s: %s %d, %s %d, %s %d", tc.answer, tc.hot, hot, tc.warm, warm, tc.cold, cold)
		}
	}
}

func TestSolveAndGiveUp(t *testing.T) {
	if r := play(t, sample, `{"guess":" Ocean "}`); r.Score != 100 || r.Status != "won" || r.Answer != "ocean" {
		t.Fatalf("%+v", r)
	}
	if r := play(t, sample, `{"giveUp":true}`); r.Status != "gaveup" || r.Answer != "ocean" || r.Word != "" {
		t.Fatalf("%+v", r)
	}
}

func TestNoLeakWhilePlaying(t *testing.T) {
	info, err := game{}.Info(sample)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []any{info, play(t, sample, `{"guess":"sea"}`), play(t, sample, `{"guess":"oceans"}`)} {
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), `"ocean"`) || strings.Contains(string(b), "answer") {
			t.Fatalf("leaked: %s", b)
		}
	}
}

func TestRejections(t *testing.T) {
	for body, code := range map[string]string{
		`{}`:                            codeInvalidGuess,
		`{"guess":""}`:                  codeInvalidGuess,
		`{"guess":"two words"}`:         codeInvalidGuess,
		`{"guess":"x1"}`:                codeInvalidGuess,
		`{"guess":"qzxqzx"}`:            codeUnknownWord,
		`{"guess":"porn"}`:              codeUnknownWord,
		`{"guess":"sea","x":1}`:         games.CodeBadMove,
		`{"guess":"sea","giveUp":true}`: games.CodeBadMove,
		`[]`:                            games.CodeBadMove,
		`{"guess":5}`:                   games.CodeBadMove,
	} {
		_, err := game{}.Move(sample, []byte(body))
		var r *games.Rejected
		if !errors.As(err, &r) || r.Code != code {
			t.Errorf("%s: %v, want %s", body, err, code)
		}
	}
}

func TestScoreCurve(t *testing.T) {
	const last = 24999
	for rank, want := range map[int]int{1: 99, 10: 90, 100: 75, 1000: 50, 5000: 25, last: 0, last + 1: 0} {
		if got := score(rank, last); got != want {
			t.Errorf("score(%d) = %d, want %d", rank, got, want)
		}
	}
	prev := 100
	for rank := 1; rank <= last; rank++ {
		s := score(rank, last)
		if s > prev || s < 0 || s > 99 {
			t.Fatalf("score(%d) = %d after %d", rank, s, prev)
		}
		prev = s
	}
}

func TestValidate(t *testing.T) {
	for _, bad := range []string{`{}`, `{"answer":""}`, `{"answer":"Ocean"}`, `{"answer":"qzxqzx"}`, `{"answer":"porn"}`, `[]`} {
		if (game{}).Validate(json.RawMessage(bad)) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestAnswers(t *testing.T) {
	answers := Answers()
	if len(answers) < 365 {
		t.Fatalf("%d answers", len(answers))
	}
	// Every answer must be in the vocabulary; a test failure names the rest.
	for _, w := range answers {
		if !wordRE.MatchString(w) || !wordvec.Contains(w) || wordvec.Blocked(w) {
			t.Errorf("bad answer %q", w)
		}
	}
}

// Every shipped puzzle is valid and can be solved, and no word repeats.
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
		if seen[p.Answer] {
			t.Errorf("%s: repeated answer", name)
		}
		seen[p.Answer] = true
		if r := play(t, raw, `{"guess":"`+p.Answer+`"}`); r.Status != "won" {
			t.Errorf("%s: cannot be won", name)
		}
	}
}

// The cost of the first guess of a day, and of every later one.
func BenchmarkFirstGuess(b *testing.B) {
	for b.Loop() {
		clear(cache)
		game{}.Move(sample, []byte(`{"guess":"sea"}`))
	}
}

func BenchmarkGuess(b *testing.B) {
	for b.Loop() {
		game{}.Move(sample, []byte(`{"guess":"sea"}`))
	}
}
