package guesstheword

import (
	"encoding/json"
	"errors"
	"testing"
)

const (
	c = Correct
	p = Present
	a = Absent
)

func TestScore(t *testing.T) {
	tests := []struct {
		name          string
		answer, guess string
		want          [WordLength]Result
	}{
		{"all correct", "MERGE", "MERGE", [5]Result{c, c, c, c, c}},
		{"all absent", "MERGE", "FLOUT", [5]Result{a, a, a, a, a}},
		{"merge/eagle", "MERGE", "EAGLE", [5]Result{p, a, p, a, c}},
		{"floor/robot", "FLOOR", "ROBOT", [5]Result{p, p, a, c, a}},
		{"robot/floor", "ROBOT", "FLOOR", [5]Result{a, a, p, c, p}},
		{"llama/alloy", "LLAMA", "ALLOY", [5]Result{p, c, p, a, a}},
		{"alloy/llama", "ALLOY", "LLAMA", [5]Result{p, c, p, a, a}},
		{"speed/abide", "SPEED", "ABIDE", [5]Result{a, a, a, p, p}},
		{"abide/speed", "ABIDE", "SPEED", [5]Result{a, a, p, a, p}},
		{"speed/erase", "SPEED", "ERASE", [5]Result{p, a, a, p, p}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Score(tc.answer, tc.guess); got != tc.want {
				t.Fatalf("Score(%s,%s) = %v, want %v", tc.answer, tc.guess, got, tc.want)
			}
		})
	}
}

func TestSolved(t *testing.T) {
	if !Solved(Score("MERGE", "MERGE")) || Solved(Score("MERGE", "EAGLE")) {
		t.Fatal("Solved wrong")
	}
}

func TestNormalizeGuess(t *testing.T) {
	if g, err := NormalizeGuess("eAgLe"); err != nil || g != "EAGLE" {
		t.Fatalf("got %q, %v", g, err)
	}
	for _, bad := range []string{"", "EAGL", "EAGLES", "EAGL1", "EAG E", "EAGL\n", "ÉAGLE", "EAGL-", "EAGL\x00", "[AGLE", "`AGLE", "{AGLE"} {
		if _, err := NormalizeGuess(bad); !errors.Is(err, ErrInvalidGuess) {
			t.Errorf("%q: err %v, want ErrInvalidGuess", bad, err)
		}
	}
}

func TestCheckGuess(t *testing.T) {
	if g, err := CheckGuess("eagle"); err != nil || g != "EAGLE" {
		t.Fatalf("got %q, %v", g, err)
	}
	if _, err := CheckGuess("QQQQQ"); !errors.Is(err, ErrNotInList) {
		t.Fatalf("err %v", err)
	}
	if _, err := CheckGuess("EAG"); !errors.Is(err, ErrInvalidGuess) {
		t.Fatalf("err %v", err)
	}
}

func TestParsePuzzle(t *testing.T) {
	if pz, err := ParsePuzzle(json.RawMessage(`{"answer":"MERGE"}`)); err != nil || pz.Answer != "MERGE" {
		t.Fatalf("got %+v, %v", pz, err)
	}
	for _, bad := range []string{`{}`, `{"answer":"merge"}`, `{"answer":"MERG"}`, `{"answer":5}`, `[]`} {
		if _, err := ParsePuzzle(json.RawMessage(bad)); !errors.Is(err, ErrBadPuzzle) {
			t.Errorf("%s: err %v", bad, err)
		}
	}
}
