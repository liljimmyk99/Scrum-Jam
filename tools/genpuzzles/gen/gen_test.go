package gen

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
)

func d(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func readAll(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		m[e.Name()] = string(b)
	}
	return m
}

func TestFreshDirWrites365(t *testing.T) {
	out := t.TempDir()
	res, err := Generate(out, GuessTheWord{}, d("2026-12-11"), 365)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Written) != 365 || len(res.Skipped) != 0 {
		t.Fatalf("written %d skipped %d", len(res.Written), len(res.Skipped))
	}
	b, _ := os.ReadFile(filepath.Join(out, "guess-the-word", "2026-12-11.json"))
	if len(b) == 0 || b[len(b)-1] != '\n' {
		t.Fatalf("bad file %q", b)
	}
}

func TestDeterministic(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	for _, o := range []string{a, b} {
		if _, err := Generate(o, GuessTheWord{}, d("2026-12-11"), 30); err != nil {
			t.Fatal(err)
		}
	}
	ma, mb := readAll(t, filepath.Join(a, "guess-the-word")), readAll(t, filepath.Join(b, "guess-the-word"))
	for k, v := range ma {
		if mb[k] != v {
			t.Fatalf("%s differs", k)
		}
	}
}

func TestSameDateSameWordRegardlessOfStart(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	if _, err := Generate(a, GuessTheWord{}, d("2026-12-11"), 20); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(b, GuessTheWord{}, d("2026-12-20"), 20); err != nil {
		t.Fatal(err)
	}
	for _, day := range []string{"2026-12-20", "2026-12-25", "2026-12-30"} {
		x, _ := os.ReadFile(filepath.Join(a, "guess-the-word", day+".json"))
		y, _ := os.ReadFile(filepath.Join(b, "guess-the-word", day+".json"))
		if len(x) == 0 || string(x) != string(y) {
			t.Fatalf("%s: %q vs %q", day, x, y)
		}
	}
}

func TestNeverOverwrites(t *testing.T) {
	out := t.TempDir()
	dir := filepath.Join(out, "guess-the-word")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	hand := "{\"answer\":\"HAND\"}\n"
	p := filepath.Join(dir, "2026-12-12.json")
	if err := os.WriteFile(p, []byte(hand), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Generate(out, GuessTheWord{}, d("2026-12-11"), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Written) != 2 || len(res.Skipped) != 1 || res.Skipped[0] != "2026-12-12" {
		t.Fatalf("%+v", res)
	}
	if b, _ := os.ReadFile(p); string(b) != hand {
		t.Fatalf("overwritten: %q", b)
	}
	res, _ = Generate(out, GuessTheWord{}, d("2026-12-11"), 3)
	if len(res.Written) != 0 || len(res.Skipped) != 3 {
		t.Fatalf("rerun %+v", res)
	}
}

func TestRoundTripAndNoDuplicates(t *testing.T) {
	out := t.TempDir()
	start := d("2026-12-11")
	if _, err := Generate(out, GuessTheWord{}, start, 365); err != nil {
		t.Fatal(err)
	}
	l := puzzles.New(os.DirFS(out), nil, nil)
	seen := map[string]bool{}
	for i := 0; i < 365; i++ {
		date := start.AddDate(0, 0, i).Format("2006-01-02")
		raw, err := l.ForDate("guess-the-word", date)
		if err != nil {
			t.Fatalf("%s: %v", date, err)
		}
		if seen[string(raw)] {
			t.Fatalf("duplicate answer on %s: %s", date, raw)
		}
		seen[string(raw)] = true
	}
}

func TestValidation(t *testing.T) {
	if _, err := Generate(t.TempDir(), GuessTheWord{}, d("2026-12-11"), 0); err == nil {
		t.Fatal("want error for 0 days")
	}
	if _, ok := Registry()["../etc"]; ok {
		t.Fatal("unexpected game")
	}
}
