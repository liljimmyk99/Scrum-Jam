package history

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func open(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir
}

func TestOpenNeedsDirectory(t *testing.T) {
	if _, err := Open(context.Background(), filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("opened a missing directory")
	}
}

func TestRecordFirstWins(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	first := Result{Game: "group-the-words", Date: "2026-12-10", Solved: true, Score: 1, OnDay: true}
	if ok, err := s.Record(ctx, first); err != nil || !ok {
		t.Fatalf("first: %v %v", ok, err)
	}
	if ok, err := s.Record(ctx, Result{Game: "group-the-words", Date: "2026-12-10", Score: 4}); err != nil || ok {
		t.Fatalf("second: %v %v", ok, err)
	}
	got, err := s.Recent(ctx, "2026-12-13", 10)
	if err != nil || len(got) != 1 || got[0] != first {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestRecordRejects(t *testing.T) {
	s, _ := open(t)
	for _, r := range []Result{
		{Game: "g", Date: "2026-02-30"},
		{Game: "g", Date: "not a date"},
		{Game: "", Date: "2026-12-10"},
		{Game: "g", Date: "2026-12-10", Score: -1},
		{Game: "g", Date: "2026-12-10", Score: MaxScore + 1},
	} {
		if _, err := s.Record(context.Background(), r); err != ErrInvalid {
			t.Errorf("%+v: got %v", r, err)
		}
	}
}

func TestRecentOrderAndLimit(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	for _, r := range []Result{
		{Game: "b", Date: "2026-12-11"},
		{Game: "a", Date: "2026-12-11"},
		{Game: "a", Date: "2026-12-12"},
		{Game: "a", Date: "2026-12-14"}, // after today: not listed
	} {
		if _, err := s.Record(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Recent(ctx, "2026-12-13", 2)
	if err != nil || len(got) != 2 || got[0].Date != "2026-12-12" || got[1].Game != "a" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestReopenKeepsDataAndSchema(t *testing.T) {
	s, dir := open(t)
	ctx := context.Background()
	if _, err := s.Record(ctx, Result{Game: "g", Date: "2026-12-10", Solved: true, OnDay: true}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s2, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	got, err := s2.Recent(ctx, "2026-12-13", 10)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName+"-wal")); err != nil {
		t.Errorf("no WAL file: %v", err)
	}
}

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestComputeStreaks(t *testing.T) {
	r := func(game, date string, solved, onDay bool) Result {
		return Result{Game: game, Date: date, Solved: solved, OnDay: onDay}
	}
	played := []Result{
		// a: solved 10, 11, 12; not played today, so 3 from yesterday.
		r("a", "2026-12-10", true, true),
		r("a", "2026-12-11", true, true),
		r("a", "2026-12-12", true, true),
		// b: solved 12, lost today: broken.
		r("b", "2026-12-12", true, true),
		r("b", "2026-12-13", false, true),
		// c: solved today and 11, but 12 was only an archive play.
		r("c", "2026-12-11", true, true),
		r("c", "2026-12-12", true, false),
		r("c", "2026-12-13", true, true),
		// d: a gap.
		r("d", "2026-12-09", true, true),
	}
	got := ComputeStreaks(played, day("2026-12-13"))
	// Team days solved: 09, 10, 11, 12, 13 (c today).
	if got.Team != 5 {
		t.Errorf("team = %d, want 5", got.Team)
	}
	want := map[string]int{"a": 3, "c": 1}
	if len(got.Games) != len(want) {
		t.Errorf("games = %v, want %v", got.Games, want)
	}
	for g, n := range want {
		if got.Games[g] != n {
			t.Errorf("%s = %d, want %d", g, got.Games[g], n)
		}
	}
}

func TestStreaksOpenToday(t *testing.T) {
	played := []Result{{Game: "a", Date: "2026-12-12", Solved: true, OnDay: true}}
	if got := ComputeStreaks(played, day("2026-12-13")); got.Team != 1 {
		t.Errorf("team = %d, want 1 (today still open)", got.Team)
	}
	if got := ComputeStreaks(played, day("2026-12-14")); got.Team != 0 || len(got.Games) != 0 {
		t.Errorf("got %+v, want broken", got)
	}
	if got := ComputeStreaks(nil, day("2026-12-14")); got.Team != 0 {
		t.Errorf("empty: %+v", got)
	}
}

func TestStreaksFromStore(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	for _, d := range []string{"2026-12-11", "2026-12-12", "2026-12-13"} {
		if _, err := s.Record(ctx, Result{Game: "a", Date: d, Solved: true, OnDay: true}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Streaks(ctx, "2026-12-13")
	if err != nil || got.Team != 3 || got.Games["a"] != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}
}
