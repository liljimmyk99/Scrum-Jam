// Package history keeps the team's daily results in SQLite: per game and date,
// whether the team solved it and one number (guesses, mistakes, points...),
// and from those the streaks shown on the hub and end panels.
//
// The deployment is one team, so there are no players or accounts. The first
// result recorded for a game and date is kept; later ones are ignored. A
// result counts toward streaks only if it was recorded on the puzzle's own day
// (OnDay); archive plays of past days are history only.
//
// Nothing but the game slug, the date, the solved flag and the number is
// stored. Every query is parameterized.
package history

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // pure Go driver "sqlite"; builds with CGO_ENABLED=0
)

// FileName is the database file inside DATA_DIR.
const FileName = "scrumjam.db"

// MaxScore is the largest number a result may carry.
const MaxScore = 99999

// Result is one game's outcome on one day.
type Result struct {
	Game   string `json:"game"`
	Date   string `json:"date"` // YYYY-MM-DD, the puzzle's day
	Solved bool   `json:"solved"`
	Score  int    `json:"score"`
	// OnDay is true when it was played on the puzzle's own day; only those
	// count toward streaks.
	OnDay bool `json:"onDay"`
}

// Store is the history database. Safe for concurrent use.
type Store struct {
	db *sql.DB
}

// migrations[i] moves the schema from user_version i to i+1. Append only.
var migrations = []string{
	`CREATE TABLE results (
		game   TEXT    NOT NULL,
		date   TEXT    NOT NULL,
		solved INTEGER NOT NULL CHECK (solved IN (0, 1)),
		score  INTEGER NOT NULL CHECK (score BETWEEN 0 AND 99999),
		on_day INTEGER NOT NULL CHECK (on_day IN (0, 1)),
		PRIMARY KEY (game, date)
	) WITHOUT ROWID;
	CREATE INDEX results_date ON results (date);`,
}

// Open opens (creating if needed) the database in dir, which must exist, and
// brings its schema up to date.
func Open(ctx context.Context, dir string) (*Store, error) {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("history: DATA_DIR is not a directory")
	}
	// WAL lets the page reads run beside a write; busy_timeout waits out a
	// lock instead of failing; temp_store keeps sort scratch in memory (the
	// image has no /tmp).
	q := url.Values{}
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "temp_store(MEMORY)")
	dsn := (&url.URL{Scheme: "file", OmitHost: true, Path: filepath.Join(dir, FileName), RawQuery: q.Encode()}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("history: open: %w", err)
	}
	// One writer at a time anyway; a small pool keeps memory low on the mini.
	db.SetMaxOpenConns(4)
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("history: connect: %w", err)
	}
	defer conn.Close()
	var mode string
	if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		return fmt.Errorf("history: WAL mode is not on")
	}
	var version int
	if err := conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("history: read schema version: %w", err)
	}
	if version > len(migrations) {
		return fmt.Errorf("history: database is newer than this binary")
	}
	for v := version; v < len(migrations); v++ {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("history: migrate: %w", err)
		}
		if _, err := tx.ExecContext(ctx, migrations[v]); err != nil {
			tx.Rollback()
			return fmt.Errorf("history: migrate to %d: %w", v+1, err)
		}
		// PRAGMA takes no parameters; v is our own integer.
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", v+1)); err != nil {
			tx.Rollback()
			return fmt.Errorf("history: migrate to %d: %w", v+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("history: migrate to %d: %w", v+1, err)
		}
	}
	return nil
}

// ErrInvalid is a result that cannot be stored (bad date or score).
var ErrInvalid = errors.New("history: invalid result")

// Record stores r unless that game and date already has a result. It reports
// whether r was stored.
func (s *Store) Record(ctx context.Context, r Result) (bool, error) {
	if _, err := time.Parse(time.DateOnly, r.Date); err != nil || r.Game == "" || r.Score < 0 || r.Score > MaxScore {
		return false, ErrInvalid
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO results (game, date, solved, score, on_day) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (game, date) DO NOTHING`,
		r.Game, r.Date, r.Solved, r.Score, r.OnDay)
	if err != nil {
		return false, fmt.Errorf("history: record: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("history: record: %w", err)
	}
	return n == 1, nil
}

// Recent returns up to limit results on or before today, newest day first,
// then by game.
func (s *Store) Recent(ctx context.Context, today string, limit int) ([]Result, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT game, date, solved, score, on_day FROM results
		 WHERE date <= ? ORDER BY date DESC, game ASC LIMIT ?`, today, limit)
	if err != nil {
		return nil, fmt.Errorf("history: recent: %w", err)
	}
	defer rows.Close()
	out := []Result{}
	for rows.Next() {
		var r Result
		if err := rows.Scan(&r.Game, &r.Date, &r.Solved, &r.Score, &r.OnDay); err != nil {
			return nil, fmt.Errorf("history: recent: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("history: recent: %w", err)
	}
	return out, nil
}

// Streaks are counts of consecutive days ending today, or yesterday while
// today is still open.
type Streaks struct {
	// Team counts days on which at least one game was solved on its day.
	Team int `json:"team"`
	// Games counts, per game slug, days on which that game was solved on its
	// day. Games with no streak are left out.
	Games map[string]int `json:"games"`
}

// maxStreakDays bounds how far back streaks are counted.
const maxStreakDays = 3660

// Streaks computes the streaks as of today (YYYY-MM-DD).
func (s *Store) Streaks(ctx context.Context, today string) (Streaks, error) {
	end, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return Streaks{}, ErrInvalid
	}
	from := end.AddDate(0, 0, -maxStreakDays).Format(time.DateOnly)
	rows, err := s.db.QueryContext(ctx,
		`SELECT game, date, solved FROM results
		 WHERE on_day = 1 AND date BETWEEN ? AND ?`, from, today)
	if err != nil {
		return Streaks{}, fmt.Errorf("history: streaks: %w", err)
	}
	defer rows.Close()
	var played []Result
	for rows.Next() {
		var r Result
		if err := rows.Scan(&r.Game, &r.Date, &r.Solved); err != nil {
			return Streaks{}, fmt.Errorf("history: streaks: %w", err)
		}
		r.OnDay = true
		played = append(played, r)
	}
	if err := rows.Err(); err != nil {
		return Streaks{}, fmt.Errorf("history: streaks: %w", err)
	}
	return ComputeStreaks(played, end), nil
}

// ComputeStreaks works out the streaks from on-day results as of today.
//
// The team streak counts back from today if any game was solved today, else
// from yesterday (today is still open). A game's streak counts back from
// today if it was solved today, is 0 if it was played and not solved today,
// and otherwise counts back from yesterday.
func ComputeStreaks(played []Result, today time.Time) Streaks {
	solvedDays := map[string]bool{}
	byGame := map[string]map[string]bool{} // game -> date -> solved
	for _, r := range played {
		if !r.OnDay {
			continue
		}
		if byGame[r.Game] == nil {
			byGame[r.Game] = map[string]bool{}
		}
		byGame[r.Game][r.Date] = r.Solved
		if r.Solved {
			solvedDays[r.Date] = true
		}
	}
	out := Streaks{Games: map[string]int{}}
	out.Team = run(today, solvedDays)
	for game, days := range byGame {
		if solved, ok := days[today.Format(time.DateOnly)]; ok && !solved {
			continue
		}
		solved := map[string]bool{}
		for d, ok := range days {
			if ok {
				solved[d] = true
			}
		}
		if n := run(today, solved); n > 0 {
			out.Games[game] = n
		}
	}
	return out
}

// run counts consecutive solved days back from today, starting at yesterday
// if today is not solved.
func run(today time.Time, solved map[string]bool) int {
	day := today
	if !solved[day.Format(time.DateOnly)] {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for n < maxStreakDays && solved[day.Format(time.DateOnly)] {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}
