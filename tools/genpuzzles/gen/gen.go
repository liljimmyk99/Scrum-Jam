// Package gen is the game-agnostic engine behind tools/genpuzzles.
//
// A Game produces the puzzle for a given day; Generate writes one JSON file
// per day under <out>/<game>/YYYY-MM-DD.json. Files are created with O_EXCL,
// so an existing file (for example a hand-written puzzle) is never replaced:
// it is reported as skipped instead. Running the generator twice is therefore
// safe, and the second run writes nothing.
//
// To add a game, implement Game in its own file and call register from init.
package gen

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
)

// Epoch is the fixed reference date. A game's day index is the number of days
// from Epoch to the puzzle's date, so a calendar date maps to the same puzzle
// no matter which start date a run used.
var Epoch = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

var nameRE = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

// Game produces the puzzle for one day.
type Game interface {
	// Name is the game's directory name under puzzles/ (^[a-z0-9-]{1,40}$).
	Name() string
	// Puzzle returns a value that marshals to the day's JSON object. day is
	// the number of days since Epoch (negative before it); date is that day.
	Puzzle(day int, date time.Time) (any, error)
}

var registry = map[string]Game{}

// register adds a generator; each generator file calls it from init.
func register(g Game) { registry[g.Name()] = g }

// Registry maps a game name to its generator.
func Registry() map[string]Game {
	m := make(map[string]Game, len(registry))
	for k, v := range registry {
		m[k] = v
	}
	return m
}

// DayIndex returns the number of whole days from Epoch to date's calendar day.
func DayIndex(date time.Time) int {
	y, m, d := date.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return int(day.Sub(Epoch).Hours() / 24)
}

// Result reports what Generate did, as YYYY-MM-DD dates.
type Result struct {
	Written []string
	Skipped []string
}

// Generate writes puzzles for days consecutive dates starting at start into
// out/<game>/. The game name and every date are validated; paths are built
// only from validated parts. Existing files are skipped, never overwritten.
func Generate(out string, g Game, start time.Time, days int) (Result, error) {
	var res Result
	name := g.Name()
	if !nameRE.MatchString(name) {
		return res, puzzles.ErrInvalidGame
	}
	if days < 1 || days > 3660 {
		return res, errors.New("genpuzzles: days must be between 1 and 3660")
	}
	dir := filepath.Join(out, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, fmt.Errorf("genpuzzles: create directory: %w", err)
	}
	y, m, d := start.Date()
	first := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	for i := 0; i < days; i++ {
		date := first.AddDate(0, 0, i)
		ds := date.Format("2006-01-02")
		if !puzzles.ValidDate(ds) {
			return res, puzzles.ErrInvalidDate
		}
		p, err := g.Puzzle(DayIndex(date), date)
		if err != nil {
			return res, fmt.Errorf("genpuzzles: %s %s: %w", name, ds, err)
		}
		b, err := json.Marshal(p)
		if err != nil {
			return res, fmt.Errorf("genpuzzles: encode %s: %w", ds, err)
		}
		b = append(b, '\n')
		f, err := os.OpenFile(filepath.Join(dir, ds+".json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			res.Skipped = append(res.Skipped, ds)
			continue
		}
		if err != nil {
			return res, fmt.Errorf("genpuzzles: create %s: %w", ds, err)
		}
		_, werr := f.Write(b)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return res, fmt.Errorf("genpuzzles: write %s: %w", ds, werr)
		}
		res.Written = append(res.Written, ds)
	}
	return res, nil
}
