// Package crackthebrackets holds the rules for Crack the Brackets: a sentence
// with nested bracketed clues, solved from the inside out. There is no fail
// state; the player may give up, which reveals every answer.
//
// A puzzle file is one string in which each clue is written as
// [clue text=ANSWER|VARIANT], and a clue's text may hold further clues:
//
//	{"text":"The [meeting held on your [body parts in shoes=FEET]=STANDUP] ran long."}
//
// The first answer is the one shown once solved. Answers are compared without
// case, spaces or punctuation.
package crackthebrackets

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

// Name is the slug.
const Name = "crack-the-brackets"

const (
	minClues   = 2
	maxClues   = 12
	maxDepth   = 4
	maxAnswers = 8
	maxText    = 600
	// maxAnswer and maxRaw cap a normalized answer and a typed guess.
	maxAnswer = 20
	maxRaw    = 40
)

// Move rejection codes (besides games.CodeBadMove).
const (
	codeInvalidGuess   = "invalid_guess"
	codeInvalidHistory = "invalid_history"
	codeOver           = "game_over"
)

// Statuses.
const (
	statusPlaying = "playing"
	statusSolved  = "solved"
	statusGaveUp  = "gave_up"
)

var (
	answerRE = regexp.MustCompile(`^[A-Z0-9][A-Z0-9 '-]*$`)
	errBad   = errors.New("crackthebrackets: bad puzzle file")
)

// part is literal text or a nested clue.
type part struct {
	text string
	clue *clue
}

type clue struct {
	id      int // post-order, so a clue follows the clues inside it
	parts   []part
	answers []string // as written; the first is displayed
}

func (c *clue) matches(norm string) bool {
	return slices.ContainsFunc(c.answers, func(a string) bool { return normalize(a) == norm })
}

type puzzle struct {
	root  []part
	clues []*clue // indexed by id
}

// normalize upper-cases s and keeps only ASCII letters and digits.
func normalize(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		}
		return -1
	}, s)
}

func parse(raw json.RawMessage) (puzzle, error) {
	var file struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &file) != nil || file.Text == "" || len(file.Text) > maxText {
		return puzzle{}, errBad
	}
	var p puzzle
	rest := file.Text
	var err error
	nested := false

	// parts reads up to the '=' that ends a clue's text, or the end of the
	// sentence at depth 0.
	var parts func(depth int) ([]part, error)
	parts = func(depth int) ([]part, error) {
		var out []part
		for {
			i := strings.IndexAny(rest, "[]=")
			if i < 0 {
				if depth > 0 {
					return nil, errBad
				}
				if rest != "" {
					out = append(out, part{text: rest})
					rest = ""
				}
				return out, nil
			}
			if i > 0 {
				out = append(out, part{text: rest[:i]})
			}
			sep := rest[i]
			rest = rest[i+1:]
			switch {
			case sep == '=' && depth > 0:
				return out, nil
			case sep != '[' || depth == maxDepth:
				return nil, errBad
			}
			nested = nested || depth > 0
			inner, err := parts(depth + 1)
			if err != nil {
				return nil, err
			}
			end := strings.IndexByte(rest, ']')
			if end < 0 || len(inner) == 0 {
				return nil, errBad
			}
			c := &clue{id: len(p.clues), parts: inner, answers: strings.Split(rest[:end], "|")}
			rest = rest[end+1:]
			p.clues = append(p.clues, c)
			out = append(out, part{clue: c})
		}
	}
	if p.root, err = parts(0); err != nil {
		return puzzle{}, err
	}
	if !nested || len(p.clues) < minClues || len(p.clues) > maxClues {
		return puzzle{}, errBad
	}
	// No answer may fit two clues, so a guess is never ambiguous.
	owner := map[string]int{}
	for _, c := range p.clues {
		if len(c.answers) > maxAnswers {
			return puzzle{}, errBad
		}
		for _, a := range c.answers {
			n := normalize(a)
			if !answerRE.MatchString(a) || len(a) > maxRaw || len(n) > maxAnswer {
				return puzzle{}, errBad
			}
			if other, ok := owner[n]; ok && other != c.id {
				return puzzle{}, errBad
			}
			owner[n] = c.id
		}
	}
	return p, nil
}

// open reports whether c can be answered: unsolved, with every clue inside it
// solved.
func open(c *clue, solved []bool) bool {
	return !solved[c.id] && !slices.ContainsFunc(c.parts, func(x part) bool { return x.clue != nil && !solved[x.clue.id] })
}

// answerOpen solves the open clue that norm answers, or returns nil.
func (p puzzle) answerOpen(norm string, solved []bool) *clue {
	for _, c := range p.clues {
		if open(c, solved) && c.matches(norm) {
			solved[c.id] = true
			return c
		}
	}
	return nil
}

type segment struct {
	Text string    `json:"text,omitempty"`
	Clue *clueView `json:"clue,omitempty"`
}

// clueView carries either the answer (solved or revealed) or the clue's text.
type clueView struct {
	ID       int       `json:"id"`
	Answer   string    `json:"answer,omitempty"`
	Revealed bool      `json:"revealed,omitempty"`
	Parts    []segment `json:"parts,omitempty"`
}

func view(parts []part, solved []bool, reveal bool) []segment {
	out := make([]segment, 0, len(parts))
	for _, x := range parts {
		if x.clue == nil {
			out = append(out, segment{Text: x.text})
			continue
		}
		v := &clueView{ID: x.clue.id}
		if solved[v.ID] || reveal {
			v.Answer = x.clue.answers[0]
			v.Revealed = !solved[v.ID]
		} else {
			v.Parts = view(x.clue.parts, solved, false)
		}
		out = append(out, segment{Clue: v})
	}
	return out
}

// filled is a clue's text with the answers of the clues inside it.
func filled(c *clue) string {
	var b strings.Builder
	for _, x := range c.parts {
		if x.clue == nil {
			b.WriteString(x.text)
		} else {
			b.WriteString(x.clue.answers[0])
		}
	}
	return b.String()
}

type info struct {
	View  []segment `json:"view"`
	Total int       `json:"total"`
}

type move struct {
	// Solved is one accepted answer per clue solved so far, in order.
	Solved []string `json:"solved"`
	// Exactly one of Guess and GiveUp is set.
	Guess  string `json:"guess"`
	GiveUp bool   `json:"giveUp"`
}

type answer struct {
	Clue   string `json:"clue"`
	Answer string `json:"answer"`
	Solved bool   `json:"solved"`
}

type reply struct {
	View   []segment `json:"view"`
	Total  int       `json:"total"`
	Solved int       `json:"solved"`
	Found  string    `json:"found,omitempty"` // what the guess solved
	Status string    `json:"status"`          // playing, solved, gave_up
	// Answers lists every clue, once the game is over.
	Answers []answer `json:"answers,omitempty"`
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Crack the Brackets" }
func (game) Blurb() string { return "Solve nested clues from the inside out." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

func (game) Info(raw json.RawMessage) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return info{View: view(p.root, make([]bool, len(p.clues)), false), Total: len(p.clues)}, nil
}

// Move replays the solved answers, then applies the guess or gives up.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	if len(m.Solved) > len(p.clues) {
		return nil, games.Reject(codeInvalidHistory)
	}
	solved := make([]bool, len(p.clues))
	for _, s := range m.Solved {
		if p.answerOpen(normalize(s), solved) == nil {
			return nil, games.Reject(codeInvalidHistory)
		}
	}
	count := len(m.Solved)
	if count == len(p.clues) {
		return nil, games.Reject(codeOver)
	}
	out := reply{Total: len(p.clues), Status: statusPlaying}
	if m.GiveUp {
		if m.Guess != "" {
			return nil, games.Reject(games.CodeBadMove)
		}
		out.Status = statusGaveUp
	} else {
		norm := normalize(m.Guess)
		if norm == "" || len(m.Guess) > maxRaw {
			return nil, games.Reject(codeInvalidGuess)
		}
		if c := p.answerOpen(norm, solved); c != nil {
			out.Found = c.answers[0]
			count++
			if count == len(p.clues) {
				out.Status = statusSolved
			}
		}
	}
	out.Solved = count
	out.View = view(p.root, solved, out.Status == statusGaveUp)
	if out.Status != statusPlaying {
		for _, c := range p.clues {
			out.Answers = append(out.Answers, answer{Clue: filled(c), Answer: c.answers[0], Solved: solved[c.id]})
		}
	}
	return out, nil
}
