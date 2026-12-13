// Package groupthewords holds the rules for Group the Words: sort sixteen
// words into four hidden sets of four, with four mistakes allowed.
//
// A puzzle file lists the sets from easiest to hardest, which is also the
// order of their colors (blue, green, orange, purple):
//
//	{"groups":[{"name":"Git commands","words":["PUSH","PULL","MERGE","FETCH"]}, ...]}
package groupthewords

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

// Name is the slug.
const Name = "group-the-words"

const (
	groupCount = 4
	groupSize  = 4
	// MaxMistakes is how many wrong guesses end the game.
	MaxMistakes = 4
)

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidGuess = "invalid_guess"
	codeRepeated     = "already_guessed"
	codeOver         = "game_over"
)

var (
	wordRE = regexp.MustCompile(`^[A-Z]{2,12}$`)
	errBad = errors.New("groupthewords: bad puzzle file")
)

// Group is one hidden set.
type Group struct {
	Name  string   `json:"name"`
	Words []string `json:"words"`
}

type puzzle struct {
	Groups []Group `json:"groups"`
}

func parse(raw json.RawMessage) (puzzle, error) {
	var p puzzle
	if err := json.Unmarshal(raw, &p); err != nil || len(p.Groups) != groupCount {
		return puzzle{}, errBad
	}
	seen := map[string]bool{}
	for _, g := range p.Groups {
		if strings.TrimSpace(g.Name) == "" || len(g.Name) > 60 || len(g.Words) != groupSize {
			return puzzle{}, errBad
		}
		for _, w := range g.Words {
			if !wordRE.MatchString(w) || seen[w] {
				return puzzle{}, errBad
			}
			seen[w] = true
		}
	}
	return p, nil
}

func (p puzzle) groupOf(word string) int {
	for i, g := range p.Groups {
		if slices.Contains(g.Words, word) {
			return i
		}
	}
	return -1
}

// words is every word, sorted so the order says nothing about the sets.
func (p puzzle) words() []string {
	var out []string
	for _, g := range p.Groups {
		out = append(out, g.Words...)
	}
	slices.Sort(out)
	return out
}

type info struct {
	Words    []string `json:"words"`
	Mistakes int      `json:"mistakes"`
}

type move struct {
	// Guesses is every guess so far, the new one last.
	Guesses [][]string `json:"guesses"`
}

type result struct {
	Group   int  `json:"group"`   // the set found, or -1
	OneAway bool `json:"oneAway"` // three of the four belong together
}

type solved struct {
	Index int      `json:"index"`
	Name  string   `json:"name"`
	Words []string `json:"words"`
}

type reply struct {
	Results      []result `json:"results"`
	Solved       []solved `json:"solved"` // in the order found
	MistakesLeft int      `json:"mistakesLeft"`
	Status       string   `json:"status"`           // playing, won, lost
	Groups       []solved `json:"groups,omitempty"` // all sets, once the game is over
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Group the Words" }
func (game) Blurb() string { return "Sort 16 words into four hidden sets." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return info{Words: p.words(), Mistakes: MaxMistakes}, nil
}

// Move replays the guesses from the start.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	// At most three correct guesses can precede the end alongside four misses.
	if len(m.Guesses) == 0 || len(m.Guesses) > groupCount+MaxMistakes-1 {
		return nil, games.Reject(codeInvalidGuess)
	}
	out := reply{Solved: []solved{}, MistakesLeft: MaxMistakes, Status: "playing"}
	found := map[int]bool{}
	tried := map[string]bool{}
	for _, guess := range m.Guesses {
		if out.Status != "playing" {
			return nil, games.Reject(codeOver)
		}
		if len(guess) != groupSize {
			return nil, games.Reject(codeInvalidGuess)
		}
		sorted := slices.Clone(guess)
		slices.Sort(sorted)
		var count [groupCount]int
		for i, w := range sorted {
			g := p.groupOf(w)
			if g < 0 || found[g] || (i > 0 && sorted[i-1] == w) {
				return nil, games.Reject(codeInvalidGuess)
			}
			count[g]++
		}
		key := strings.Join(sorted, " ")
		if tried[key] {
			return nil, games.Reject(codeRepeated)
		}
		tried[key] = true

		res := result{Group: -1}
		for g, n := range count {
			switch n {
			case groupSize:
				res.Group = g
			case groupSize - 1:
				res.OneAway = true
			}
		}
		out.Results = append(out.Results, res)
		if res.Group >= 0 {
			found[res.Group] = true
			out.Solved = append(out.Solved, p.solved(res.Group))
			if len(found) == groupCount {
				out.Status = "won"
			}
		} else {
			out.MistakesLeft--
			if out.MistakesLeft == 0 {
				out.Status = "lost"
			}
		}
	}
	if out.Status != "playing" {
		for g := range p.Groups {
			out.Groups = append(out.Groups, p.solved(g))
		}
	}
	return out, nil
}

func (p puzzle) solved(i int) solved {
	return solved{Index: i, Name: p.Groups[i].Name, Words: p.Groups[i].Words}
}
