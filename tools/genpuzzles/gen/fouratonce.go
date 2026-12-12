package gen

import (
	"encoding/json"
	"math/rand/v2"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
)

// Fixed PCG seed words for the Four at Once shuffle. Changing them changes
// every future puzzle, so leave them alone once puzzles have been published.
const (
	fourSeed1 = 0x3f84d5b5b5470917
	fourSeed2 = 0xc0ac29b7c97c50dd
)

// FourAtOnce picks four answers a day from a shuffle of the answer list: day i
// takes the i-th block of four, wrapping around. A word that is that day's
// Guess the Word answer is replaced by one from the far side of the list.
type FourAtOnce struct{}

func init() { register(FourAtOnce{}) }

func (FourAtOnce) Name() string { return "four-at-once" }

func (FourAtOnce) Puzzle(day int, date time.Time) (any, error) {
	daily, err := GuessTheWord{}.Puzzle(day, date)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(daily)
	if err != nil {
		return nil, err
	}
	other, err := guesstheword.ParsePuzzle(b)
	if err != nil {
		return nil, err
	}

	words := guesstheword.Answers() // sorted copy
	r := rand.New(rand.NewPCG(fourSeed1, fourSeed2))
	r.Shuffle(len(words), func(i, j int) { words[i], words[j] = words[j], words[i] })
	n := len(words)
	at := func(i int) string { return words[((i%n)+n)%n] }

	picked := make([]string, 0, 4)
	spare := day*4 + n/2
	for k := range 4 {
		w := at(day*4 + k)
		if w == other.Answer {
			// The far-side word cannot also be in today's block.
			w = at(spare)
		}
		picked = append(picked, w)
	}
	return struct {
		Answers []string `json:"answers"`
	}{picked}, nil
}
