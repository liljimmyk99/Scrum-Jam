package gen

import (
	"slices"
	"testing"
)

func TestFourAtOnce(t *testing.T) {
	start := d("2026-12-11")
	for i := range 365 {
		date := start.AddDate(0, 0, i)
		day := DayIndex(date)
		p, err := FourAtOnce{}.Puzzle(day, date)
		if err != nil {
			t.Fatal(err)
		}
		again, _ := FourAtOnce{}.Puzzle(day, date)
		words := p.(struct {
			Answers []string `json:"answers"`
		}).Answers
		if !slices.Equal(words, again.(struct {
			Answers []string `json:"answers"`
		}).Answers) {
			t.Fatalf("%v: not deterministic", date)
		}
		daily, _ := GuessTheWord{}.Puzzle(day, date)
		unique := slices.Clone(words)
		slices.Sort(unique)
		if len(slices.Compact(unique)) != 4 || slices.Contains(words, daily.(struct {
			Answer string `json:"answer"`
		}).Answer) {
			t.Fatalf("%v: %v", date, words)
		}
	}
}
