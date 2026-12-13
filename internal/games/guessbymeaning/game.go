// Package guessbymeaning holds the rules for Guess by Meaning: find one secret
// word, each guess scored 0 to 100 by how close its meaning is.
//
// A puzzle file is just the word:
//
//	{"answer":"ocean"}
//
// The score comes from the guess's place among every vocabulary word ordered
// by closeness to the answer (see score), not from the raw cosine, which is
// bunched in a narrow range and differs from word to word.
package guessbymeaning

import (
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordvec"
)

// Name is the slug.
const Name = "guess-by-meaning"

const maxLength = 15

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidGuess = "invalid_guess"
	codeUnknownWord  = "unknown_word"
)

var (
	wordRE = regexp.MustCompile(`^[a-z]{2,15}$`)
	errBad = errors.New("guessbymeaning: bad puzzle file")
)

type puzzle struct {
	Answer string `json:"answer"`
}

// usable reports whether a word can be a daily answer.
func usable(w string) bool { return wordvec.Contains(w) && !wordvec.Blocked(w) }

func parse(raw json.RawMessage) (puzzle, error) {
	var p puzzle
	if err := json.Unmarshal(raw, &p); err != nil || !wordRE.MatchString(p.Answer) || !usable(p.Answer) {
		return puzzle{}, errBad
	}
	return p, nil
}

type info struct {
	MaxLength int `json:"maxLength"`
}

// move is one guess, or giving up.
type move struct {
	Guess  string `json:"guess"`
	GiveUp bool   `json:"giveUp"`
}

type reply struct {
	Word   string `json:"word,omitempty"` // the guess as scored
	Score  int    `json:"score"`
	Status string `json:"status"`           // playing, won, gaveup
	Answer string `json:"answer,omitempty"` // only once the game is over
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Guess by Meaning" }
func (game) Blurb() string { return "Every guess is scored by how close its meaning is." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	if _, err := parse(raw); err != nil {
		return nil, err
	}
	return info{MaxLength: maxLength}, nil
}

// Move scores one guess. It needs no history: guesses do not affect each other.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	if m.GiveUp {
		if m.Guess != "" {
			return nil, games.Reject(games.CodeBadMove)
		}
		return reply{Status: "gaveup", Answer: p.Answer}, nil
	}
	word := strings.ToLower(strings.TrimSpace(m.Guess))
	if !wordRE.MatchString(word) {
		return nil, games.Reject(codeInvalidGuess)
	}
	if word == p.Answer {
		return reply{Word: word, Score: 100, Status: "won", Answer: p.Answer}, nil
	}
	guess, ok := wordvec.Rank(word)
	if !ok || wordvec.Blocked(word) {
		return nil, games.Reject(codeUnknownWord)
	}
	answer, _ := wordvec.Rank(p.Answer)
	rank := closeness(answer, guess)
	return reply{Word: word, Score: score(rank, wordvec.Len()-1), Status: "playing"}, nil
}

// cacheSize is how many answers keep their sorted similarities (about 100 KB
// each). A day has one answer; a few more cover midnight and old pages.
const cacheSize = 4

var (
	mu    sync.Mutex
	cache = map[int][]float32{}
)

// sortedSimilarities is every other word's similarity to the answer,
// ascending. Computing it takes a few million multiplications, so it is kept.
func sortedSimilarities(answer int) []float32 {
	mu.Lock()
	defer mu.Unlock()
	if s, ok := cache[answer]; ok {
		return s
	}
	n := wordvec.Len()
	s := make([]float32, 0, n-1)
	for i := 0; i < n; i++ {
		if i != answer {
			s = append(s, wordvec.Similarity(answer, i))
		}
	}
	slices.Sort(s)
	if len(cache) >= cacheSize {
		clear(cache)
	}
	cache[answer] = s
	return s
}

// closeness is the guess's place among the words nearest the answer: 1 is the
// nearest.
func closeness(answer, guess int) int {
	s := sortedSimilarities(answer)
	sim := wordvec.Similarity(answer, guess)
	at, _ := slices.BinarySearch(s, math.Nextafter32(sim, 2)) // first above sim
	return 1 + len(s) - at
}

// score maps a place (1 to last) to 0..99, straight lines in the logarithm of
// the place between these points. So the 100 nearest words are 75 and up, the
// nearest 1,000 are 50 and up, the nearest 5,000 are 25 and up.
func score(rank, last int) int {
	points := []struct{ rank, score int }{{1, 99}, {10, 90}, {100, 75}, {1000, 50}, {5000, 25}, {last, 0}}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if rank <= b.rank {
			t := math.Log(float64(max(rank, 1))/float64(a.rank)) / math.Log(float64(b.rank)/float64(a.rank))
			return int(math.Round(float64(a.score) + t*float64(b.score-a.score)))
		}
	}
	return 0
}
