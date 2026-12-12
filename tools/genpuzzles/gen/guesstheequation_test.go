package gen

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheequation"
)

func equationFor(t *testing.T, date string) string {
	t.Helper()
	p, err := GuessTheEquation{}.Puzzle(DayIndex(d(date)), d(date))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(p)
	var v struct {
		Equation string `json:"equation"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v.Equation
}

func TestEquationsForAYear(t *testing.T) {
	// No zero operand or leading zero, and no times or divide by one.
	trivial := regexp.MustCompile(`(^|[+*/=-])0|[*/]1([+*/=-]|$)|(^|[+=-])1[*/]`)
	seen := map[string]bool{}
	start := d("2026-12-11")
	for i := range 365 {
		date := start.AddDate(0, 0, i).Format("2006-01-02")
		e := equationFor(t, date)
		if !guesstheequation.Check(e) || trivial.MatchString(e) {
			t.Errorf("%s: bad equation %s", date, e)
		}
		if seen[e] {
			t.Errorf("%s: repeated %s", date, e)
		}
		seen[e] = true
		if equationFor(t, date) != e {
			t.Errorf("%s: not deterministic", date)
		}
	}
}

func TestEquationBeforeEpoch(t *testing.T) {
	if e := equationFor(t, "2025-12-30"); !guesstheequation.Check(e) {
		t.Fatalf("%q", e)
	}
}

func TestEquationFilter(t *testing.T) {
	for _, pool := range equationPools() {
		if len(pool) < 200 {
			t.Fatalf("pool of %d is too small", len(pool))
		}
		for _, e := range pool {
			if !guesstheequation.Check(e) {
				t.Fatalf("untrue %s", e)
			}
		}
	}
}
