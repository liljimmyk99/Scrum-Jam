package daily

import (
	"encoding/json"
	"errors"
	"slices"

	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

// Option error codes, sent to the host.
const (
	ErrInvalidOptions = rooms.Error("invalid_options")
	ErrNoPuzzle       = rooms.Error("no_puzzle") // none for that game and day, or a future day
)

// Puzzles is where the puzzle files come from (*puzzles.Loader).
type Puzzles interface {
	ForDate(game, date string) (json.RawMessage, error)
}

// Choice is one game the host may pick, for Info.Setup.
type Choice struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// Choices lists the adapters for the host.
func Choices(adapters []Adapter) []Choice {
	out := make([]Choice, len(adapters))
	for i, a := range adapters {
		out[i] = Choice{a.Slug(), a.Title()}
	}
	return out
}

// Picked is the puzzle a round plays.
type Picked struct {
	Adapter Adapter
	Puzzle  json.RawMessage // never sent
	Date    string
	Today   bool     // Date was today when the round started
	Board   any      // spoiler-free, for everyone
	Answer  []string // for the reveal only
}

// Pick loads the puzzle of game (a slug; "" for the first adapter) for date
// (YYYY-MM-DD; "" for today). game and date are untrusted: a game not
// offered or a bad date is ErrInvalidOptions, and a day without that
// puzzle or after today is ErrNoPuzzle.
func Pick(adapters []Adapter, p Puzzles, today, game, date string) (Picked, error) {
	if game == "" {
		game = adapters[0].Slug()
	}
	i := slices.IndexFunc(adapters, func(a Adapter) bool { return a.Slug() == game })
	if i < 0 {
		return Picked{}, ErrInvalidOptions
	}
	if date == "" {
		date = today
	}
	if !puzzles.ValidDate(date) {
		return Picked{}, ErrInvalidOptions
	}
	if date > today { // ISO dates compare as strings; never a future answer
		return Picked{}, ErrNoPuzzle
	}
	a := adapters[i]
	raw, err := p.ForDate(a.Slug(), date)
	if errors.Is(err, puzzles.ErrNotFound) {
		return Picked{}, ErrNoPuzzle
	}
	if err != nil {
		return Picked{}, err
	}
	board, err := a.Board(raw)
	if err != nil {
		return Picked{}, err
	}
	answer, err := a.Answer(raw)
	if err != nil {
		return Picked{}, err
	}
	return Picked{Adapter: a, Puzzle: raw, Date: date, Today: date == today, Board: board, Answer: answer}, nil
}
