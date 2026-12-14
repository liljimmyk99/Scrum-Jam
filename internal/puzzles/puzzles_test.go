package puzzles

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func fixture() fstest.MapFS {
	return fstest.MapFS{
		"guess-the-word/2026-02-28.json": {Data: []byte(`{"answer": "MERGE"}`)},
		"guess-the-word/2026-03-01.json": {Data: []byte(`{"answer": "SPRINT"}`)},
		"guess-the-word/2026-03-02.json": {Data: []byte(`{"answer": `)},
		"guess-the-word/2026-03-03.json": {Data: []byte(`["not","an","object"]`)},
		"guess-the-word/2026-03-04.json": {Data: []byte(`null`)},
		"secret.json":                    {Data: []byte(`{"answer":"LEAK"}`)},
	}
}

func clock(s string) func() time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return func() time.Time { return t }
}

func mustLoc(t *testing.T, name string) *time.Location {
	t.Helper()
	l, err := time.LoadLocation(name)
	if err != nil {
		t.Skipf("tz data unavailable: %v", err)
	}
	return l
}

func TestTodayTimeZoneBoundary(t *testing.T) {
	now := clock("2026-03-01T03:30:00Z")
	cases := []struct{ zone, date, answer string }{
		{"America/New_York", "2026-02-28", `{"answer": "MERGE"}`},
		{"Asia/Tokyo", "2026-03-01", `{"answer": "SPRINT"}`},
	}
	for _, c := range cases {
		l := New(fixture(), mustLoc(t, c.zone), now)
		date, raw, err := l.Today("guess-the-word")
		if err != nil || date != c.date || string(raw) != c.answer {
			t.Errorf("%s: got %q %q %v", c.zone, date, raw, err)
		}
	}
}

func TestTodayMissing(t *testing.T) {
	l := New(fixture(), time.UTC, clock("2030-01-01T00:00:00Z"))
	if _, _, err := l.Today("guess-the-word"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, _, err := l.Today("../x"); !errors.Is(err, ErrInvalidGame) {
		t.Fatalf("got %v", err)
	}
}

func TestForDate(t *testing.T) {
	l := New(fixture(), time.UTC, nil)
	raw, err := l.ForDate("guess-the-word", "2026-02-28")
	if err != nil || string(raw) != `{"answer": "MERGE"}` {
		t.Fatalf("got %q %v", raw, err)
	}
	if _, err := l.ForDate("guess-the-word", "2026-01-01"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing date: %v", err)
	}
	if _, err := l.ForDate("other-game", "2026-02-28"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing game: %v", err)
	}
}

func TestMalformed(t *testing.T) {
	l := New(fixture(), time.UTC, nil)
	for _, d := range []string{"2026-03-02", "2026-03-03", "2026-03-04"} {
		_, err := l.ForDate("guess-the-word", d)
		if !errors.Is(err, ErrMalformed) || errors.Is(err, ErrNotFound) {
			t.Errorf("%s: got %v", d, err)
		}
	}
}

func TestInvalidDates(t *testing.T) {
	l := New(fixture(), time.UTC, nil)
	for _, d := range []string{
		"2026-02-30", "2026-13-01", "2026-00-10", "2026-02-29", "2026-2-28",
		"26-02-28", "2026/02/28", "2026-02-28 ", " 2026-02-28", "", "today",
		"2026-02-28.json", "٢٠٢٦-٠٢-٢٨", "2026-02-28\x00",
	} {
		if ValidDate(d) {
			t.Errorf("ValidDate(%q) = true", d)
		}
		if _, err := l.ForDate("guess-the-word", d); !errors.Is(err, ErrInvalidDate) {
			t.Errorf("ForDate(%q): got %v", d, err)
		}
	}
	for _, d := range []string{"2026-02-28", "2024-02-29", "0001-01-01"} {
		if !ValidDate(d) {
			t.Errorf("ValidDate(%q) = false", d)
		}
	}
}

func TestPathTraversal(t *testing.T) {
	l := New(fixture(), time.UTC, nil)
	bad := []string{
		"../", "..", "../guess-the-word", "guess-the-word/..", "..%2f", "..%2fguess-the-word",
		"/etc/passwd", "/guess-the-word", "guess-the-word/", "a/b", "gu\x00ess", "guess-the-word\x00",
		`..\`, `guess-the-word\..`, `\guess-the-word`, `a\b`, "Guess-The-Word", "", ".",
		"abcdefghijklmnopqrstuvwxyzabcdefghijklmnopq", // 43 chars
	}
	for _, g := range bad {
		if _, err := l.ForDate(g, "2026-02-28"); !errors.Is(err, ErrInvalidGame) {
			t.Errorf("game %q: got %v", g, err)
		}
		if _, _, err := l.Today(g); !errors.Is(err, ErrInvalidGame) {
			t.Errorf("Today game %q: got %v", g, err)
		}
	}
	dates := []string{
		"../secret", "../../secret", "..%2f2026-02-28", "/etc/passwd", "/2026-02-28",
		"2026-02-28\x00", "\x00", `..\2026-02-28`, `2026-02-28\`, `..\..\secret`,
		"guess-the-word/2026-02-28", "../guess-the-word/2026-02-28",
	}
	for _, d := range dates {
		if _, err := l.ForDate("guess-the-word", d); !errors.Is(err, ErrInvalidDate) {
			t.Errorf("date %q: got %v", d, err)
		}
	}
}

func TestEscapeViaFS(t *testing.T) {
	// A game name that is syntactically fine must not reach files outside <game>/.
	l := New(fixture(), time.UTC, nil)
	if _, err := l.ForDate("secret", "2026-02-28"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestDates(t *testing.T) {
	fsys := fixture()
	fsys["guess-the-word/notes.txt"] = &fstest.MapFile{Data: []byte("x")}
	fsys["guess-the-word/2026-02-30.json"] = &fstest.MapFile{Data: []byte(`{}`)}
	fsys["guess-the-word/2026-01-01.json/x"] = &fstest.MapFile{Data: []byte(`{}`)} // a folder, not a file
	l := New(fsys, time.UTC, nil)
	got, err := l.Dates("guess-the-word")
	want := []string{"2026-02-28", "2026-03-01", "2026-03-02", "2026-03-03", "2026-03-04"}
	if err != nil || strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v %v", got, err)
	}
	if got, err := l.Dates("no-such-game"); err != nil || len(got) != 0 {
		t.Fatalf("missing game: %v %v", got, err)
	}
	if _, err := l.Dates("../x"); !errors.Is(err, ErrInvalidGame) {
		t.Fatalf("got %v", err)
	}
}
