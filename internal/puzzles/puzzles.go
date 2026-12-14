// Package puzzles loads the daily puzzle file for a game.
//
// # File convention
//
// There is one JSON file per game per day, at <game>/YYYY-MM-DD.json inside
// the puzzles file system (on disk: puzzles/<game>/YYYY-MM-DD.json). Each file
// is a single JSON object. Its fields are specific to the game; the loader
// does not look inside it and returns the raw JSON, and each game package
// decodes it. Guess the Word, for example, uses:
//
//	{"answer": "MERGE"}
//
// Hand-written and generated files share the same names and format. The loader
// has no notion of which is which: it reads whatever file exists for that
// date, so a hand-written file overrides a generated one simply by replacing
// it (or by being written first, if the generator skips existing files).
//
// # Safety
//
// The game name and date are validated before any path is built, and the path
// is built with path.Join from the validated parts only (fs.FS paths always
// use forward slashes). Errors never include the requested game or date.
package puzzles

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

// maxFileSize caps how much of a puzzle file is read.
const maxFileSize = 1 << 20

var gameRE = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

// Errors returned by the loader; test with errors.Is.
var (
	ErrInvalidGame = errors.New("puzzles: invalid game name")
	ErrInvalidDate = errors.New("puzzles: invalid date")
	ErrNotFound    = errors.New("puzzles: no puzzle for that game and date")
	ErrMalformed   = errors.New("puzzles: puzzle file is not a valid JSON object")
)

// ValidDate reports whether s is a real calendar date written as YYYY-MM-DD
// (exactly four, two and two ASCII digits, no surrounding space).
func ValidDate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if i == 4 || i == 7 {
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Format("2006-01-02") == s
}

// Loader reads daily puzzle files from a file system.
type Loader struct {
	fsys fs.FS
	loc  *time.Location
	now  func() time.Time
}

// New returns a Loader reading from fsys, which is rooted at the puzzles
// directory (os.DirFS("puzzles"), an embed, or fstest.MapFS in tests). loc
// decides which calendar day it is now; now is the clock (time.Now in
// production). A nil loc means UTC and a nil now means time.Now.
func New(fsys fs.FS, loc *time.Location, now func() time.Time) *Loader {
	if loc == nil {
		loc = time.UTC
	}
	if now == nil {
		now = time.Now
	}
	return &Loader{fsys: fsys, loc: loc, now: now}
}

// Today returns today's date in the loader's time zone as YYYY-MM-DD, and the
// raw JSON of that day's puzzle for game.
func (l *Loader) Today(game string) (date string, raw json.RawMessage, err error) {
	if !gameRE.MatchString(game) {
		return "", nil, ErrInvalidGame
	}
	date = l.now().In(l.loc).Format("2006-01-02")
	raw, err = l.ForDate(game, date)
	if err != nil {
		return "", nil, err
	}
	return date, raw, nil
}

// ForDate returns the raw JSON of the puzzle for game on date (YYYY-MM-DD).
// It returns ErrInvalidGame, ErrInvalidDate, ErrNotFound, or ErrMalformed
// (the file exists but is not a JSON object).
func (l *Loader) ForDate(game, date string) (json.RawMessage, error) {
	if !gameRE.MatchString(game) {
		return nil, ErrInvalidGame
	}
	if !ValidDate(date) {
		return nil, ErrInvalidDate
	}
	f, err := l.fsys.Open(path.Join(game, date+".json"))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("puzzles: open puzzle file: %w", err)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("puzzles: read puzzle file: %w", err)
	}
	if len(b) > maxFileSize || !json.Valid(b) {
		return nil, ErrMalformed
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(b, &obj) != nil || obj == nil {
		return nil, ErrMalformed
	}
	return json.RawMessage(b), nil
}

// Dates returns the dates (YYYY-MM-DD, oldest first) that have a puzzle file
// for game, including future ones: callers decide what may be shown. Names
// that are not a valid date plus ".json" are skipped. A game with no folder
// has no dates. It returns ErrInvalidGame for a bad name.
func (l *Loader) Dates(game string) ([]string, error) {
	if !gameRE.MatchString(game) {
		return nil, ErrInvalidGame
	}
	entries, err := fs.ReadDir(l.fsys, game)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("puzzles: list puzzle files: %w", err)
	}
	var dates []string
	for _, e := range entries {
		date, ok := strings.CutSuffix(e.Name(), ".json")
		if ok && e.Type().IsRegular() && ValidDate(date) {
			dates = append(dates, date)
		}
	}
	sort.Strings(dates)
	return dates, nil
}
