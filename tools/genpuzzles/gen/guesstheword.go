package gen

import (
	"math/rand/v2"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
)

// Fixed PCG seed words for the Guess the Word shuffle. Changing them changes
// every future puzzle, so leave them alone once puzzles have been published.
const (
	guessSeed1 = 0x5c12a3b9d7e4f601
	guessSeed2 = 0x9e3779b97f4a7c15
)

// GuessTheWord picks daily answers from the answer list. The list is shuffled
// once with a PCG generator seeded from constants, and day i (days since
// Epoch) gets the i-th word, wrapping around when the list runs out.
type GuessTheWord struct{}

func init() { register(GuessTheWord{}) }

func (GuessTheWord) Name() string { return "guess-the-word" }

func (GuessTheWord) Puzzle(day int, _ time.Time) (any, error) {
	words := guesstheword.Answers() // sorted copy
	r := rand.New(rand.NewPCG(guessSeed1, guessSeed2))
	r.Shuffle(len(words), func(i, j int) { words[i], words[j] = words[j], words[i] })
	n := len(words)
	idx := ((day % n) + n) % n
	return struct {
		Answer string `json:"answer"`
	}{words[idx]}, nil
}
