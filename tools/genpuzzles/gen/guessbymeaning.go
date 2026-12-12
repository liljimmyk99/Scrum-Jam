package gen

import (
	"math/rand/v2"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guessbymeaning"
)

// Fixed PCG seed words for the Guess by Meaning shuffle; leave them alone once
// puzzles have been published.
const (
	meaningSeed1 = 0x3b7f19c2a8d50e47
	meaningSeed2 = 0xc2b2ae3d27d4eb4f
)

// GuessByMeaning picks daily secret words like GuessTheWord does: the answer
// list is shuffled once and day i gets the i-th word.
type GuessByMeaning struct{}

func init() { register(GuessByMeaning{}) }

func (GuessByMeaning) Name() string { return guessbymeaning.Name }

func (GuessByMeaning) Puzzle(day int, _ time.Time) (any, error) {
	words := guessbymeaning.Answers()
	r := rand.New(rand.NewPCG(meaningSeed1, meaningSeed2))
	r.Shuffle(len(words), func(i, j int) { words[i], words[j] = words[j], words[i] })
	n := len(words)
	return struct {
		Answer string `json:"answer"`
	}{words[((day%n)+n)%n]}, nil
}
