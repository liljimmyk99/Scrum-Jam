package gen

import (
	"testing"
	"time"
)

func TestGuessByMeaningYearHasNoRepeats(t *testing.T) {
	seen := map[any]bool{}
	for i := 0; i < 365; i++ {
		date := d("2026-12-11").Add(time.Duration(i) * 24 * time.Hour)
		p, err := GuessByMeaning{}.Puzzle(DayIndex(date), date)
		if err != nil || seen[p] {
			t.Fatalf("day %d: %v %v", i, p, err)
		}
		seen[p] = true
	}
}
