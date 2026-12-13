// Package oneclueeach is the One Clue Each room game: one player guesses a
// secret word from the others' one-word clues, but clues that match each other
// are thrown out. The team plays together and shares the points.
package oneclueeach

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

func init() { rooms.Register(Game{}) }

// The shape of a round. A turn is one secret word.
const (
	TurnsPerRound = 5
	ClueTime      = 45 * time.Second
	GuessTime     = 45 * time.Second
	RevealTime    = 15 * time.Second
	MaxLength     = 24 // of a clue or a guess, in characters
)

// The phases of a turn.
const (
	phaseClue   = "clue"
	phaseGuess  = "guess"
	phaseReveal = "reveal"
)

// How a turn ended.
const (
	resultCorrect = "correct"
	resultWrong   = "wrong"
	resultPassed  = "passed"
	resultTimeout = "timeout"
	resultAway    = "away"
)

// Why a clue was removed.
const (
	whyMatched = "matched"
	whySecret  = "secret"
)

// Game implements rooms.Game.
type Game struct{}

// Info implements rooms.Game.
func (Game) Info() rooms.Info {
	return rooms.Info{
		Slug:  "one-clue-each",
		Title: "One Clue Each",
		Blurb: "Help a teammate guess the word with one-word clues. Matching clues are thrown out.",
		HowTo: []string{
			"One player guesses. Everyone else sees the secret word and writes a one-word clue.",
			"Clues that match each other are removed before the guesser sees them.",
			"The guesser gets one guess. The team scores a point for each word guessed.",
		},
		MinPlayers: rooms.MinPlayers,
	}
}

// NewRound implements rooms.Game.
func (Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	r := &round{players: players, env: env}
	for _, i := range env.Rand.Perm(len(words))[:TurnsPerRound] {
		r.words = append(r.words, words[i])
	}
	r.open()
	return r, nil
}

type clue struct {
	text string
	why  string // why it was removed, once the clue phase ends; "" if it survived
}

type round struct {
	players  []rooms.Player
	env      rooms.Env
	words    []string
	at       int // the current turn
	phase    string
	done     bool
	deadline time.Time
	clues    map[string]clue // of the current turn, by player id
	guess    string
	result   string
	points   int
}

func (r *round) guesser() rooms.Player { return r.players[r.at%len(r.players)] }

// open starts the clue phase of the current turn.
func (r *round) open() {
	r.phase, r.clues, r.guess, r.result = phaseClue, map[string]clue{}, "", ""
	r.deadline = r.env.Now().Add(ClueTime)
}

// closeClues removes clues that match and hands over to the guesser.
func (r *round) closeClues() {
	secret := key(r.words[r.at])
	marked := map[string]clue{}
	for id, c := range r.clues {
		k := key(c.text)
		for other, o := range r.clues {
			if other != id && samePlural(k, key(o.text)) {
				c.why = whyMatched
			}
		}
		if formOf(k, secret) {
			c.why = whySecret
		}
		marked[id] = c
	}
	r.clues = marked
	r.phase = phaseGuess
	r.deadline = r.env.Now().Add(GuessTime)
}

func (r *round) reveal(result string) {
	r.phase, r.result = phaseReveal, result
	r.deadline = r.env.Now().Add(RevealTime)
	if result == resultCorrect {
		r.points++
	}
}

// next moves on from a reveal.
func (r *round) next() {
	if r.at+1 >= len(r.words) {
		r.done = true
		return
	}
	r.at++
	r.open()
}

// Move takes one of these, where turn is the number shown, from 1:
//
//	{"turn":n,"clue":"word"}   a clue giver, in the clue phase
//	{"turn":n,"guess":"word"}  the guesser, in the guess phase
//	{"turn":n,"pass":true}     the guesser, in the guess phase
//	{"turn":n,"next":true}     anyone, after the reveal
func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Turn  int     `json:"turn"`
		Clue  *string `json:"clue"`
		Guess *string `json:"guess"`
		Pass  bool    `json:"pass"`
		Next  bool    `json:"next"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil {
		return rooms.ErrInvalidMove
	}
	var phase string
	kinds := 0
	for _, k := range []struct {
		set   bool
		phase string
	}{{m.Clue != nil, phaseClue}, {m.Guess != nil, phaseGuess}, {m.Pass, phaseGuess}, {m.Next, phaseReveal}} {
		if k.set {
			phase = k.phase
			kinds++
		}
	}
	if kinds != 1 {
		return rooms.ErrInvalidMove
	}
	if r.done || m.Turn != r.at+1 || r.phase != phase {
		return rooms.Error("too_late")
	}
	isGuesser := id == r.guesser().ID
	switch {
	case m.Next:
		r.next()
	case m.Clue != nil:
		if isGuesser {
			return rooms.Error("not_your_job")
		}
		text, err := rooms.CleanText(*m.Clue, MaxLength)
		if err != nil {
			return err
		}
		if strings.ContainsRune(text, ' ') || key(text) == "" {
			return rooms.Error("one_word")
		}
		r.clues[id] = clue{text: text}
	case !isGuesser:
		return rooms.Error("not_your_job")
	case m.Pass:
		r.reveal(resultPassed)
	default:
		text, err := rooms.CleanText(*m.Guess, MaxLength)
		if err != nil {
			return err
		}
		if key(text) == "" {
			return rooms.ErrInvalidMove
		}
		r.guess = text
		if samePlural(key(text), key(r.words[r.at])) {
			r.reveal(resultCorrect)
		} else {
			r.reveal(resultWrong)
		}
	}
	return nil
}

// Advance implements rooms.Advancer.
func (r *round) Advance(connected []string) bool {
	if r.done {
		return false
	}
	over := !r.env.Now().Before(r.deadline)
	switch r.phase {
	case phaseClue:
		givers, waiting := 0, 0
		for _, id := range connected {
			if id == r.guesser().ID {
				continue
			}
			givers++
			if _, sent := r.clues[id]; !sent {
				waiting++
			}
		}
		// With no clue giver here the timer decides.
		if !over && (givers == 0 || waiting > 0) {
			return false
		}
		r.closeClues()
		if !slices.Contains(connected, r.guesser().ID) {
			r.reveal(resultAway)
		}
	case phaseGuess:
		switch {
		case !slices.Contains(connected, r.guesser().ID):
			r.reveal(resultAway)
		case over:
			r.reveal(resultTimeout)
		default:
			return false
		}
	default:
		if !over {
			return false
		}
		r.next()
	}
	return true
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.done }

type person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type shownClue struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Text    string `json:"text,omitempty"` // absent if removed and you may not see it
	Removed bool   `json:"removed"`
	Why     string `json:"why,omitempty"` // "matched" or "secret"
}

type view struct {
	Turn        int         `json:"turn"`
	Total       int         `json:"total"`
	Phase       string      `json:"phase"`
	Guesser     person      `json:"guesser"`
	SecondsLeft int         `json:"secondsLeft"`
	Points      int         `json:"points"`
	CluesIn     int         `json:"cluesIn"`
	ClueGivers  int         `json:"clueGivers"`
	Word        string      `json:"word,omitempty"`
	YourClue    string      `json:"yourClue,omitempty"`
	Clues       []shownClue `json:"clues,omitempty"` // once the clue phase ends
	Guess       string      `json:"guess,omitempty"`
	Result      string      `json:"result,omitempty"`
}

// View implements rooms.Round. Until the reveal, only a clue giver gets the
// word and the removed clues; the guesser and watchers do not.
func (r *round) View(id string) any {
	g := r.guesser()
	v := view{
		Turn: r.at + 1, Total: len(r.words), Phase: r.phase, Guesser: person{g.ID, g.Name},
		SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline), Points: r.points,
		CluesIn: len(r.clues), ClueGivers: len(r.players) - 1,
		YourClue: r.clues[id].text,
	}
	revealed := r.phase == phaseReveal
	inTheKnow := revealed || id != g.ID && slices.ContainsFunc(r.players, func(p rooms.Player) bool { return p.ID == id })
	if inTheKnow {
		v.Word = r.words[r.at]
	}
	if r.phase != phaseClue {
		for _, p := range r.players {
			c, sent := r.clues[p.ID]
			if !sent {
				continue
			}
			s := shownClue{ID: p.ID, Name: p.Name, Removed: c.why != ""}
			if inTheKnow || !s.Removed {
				s.Text = c.text
			}
			if inTheKnow {
				s.Why = c.why
			}
			v.Clues = append(v.Clues, s)
		}
	}
	if revealed {
		v.Guess, v.Result = r.guess, r.result
	}
	return v
}

// Scores implements rooms.Round. Everyone gets the team's points.
func (r *round) Scores() []rooms.Score {
	out := make([]rooms.Score, len(r.players))
	for i, p := range r.players {
		out[i] = rooms.Score{PlayerID: p.ID, Points: r.points}
	}
	return out
}

// Highlights implements rooms.Round.
func (r *round) Highlights() []rooms.Highlight {
	return []rooms.Highlight{{Label: "Words guessed", Text: fmt.Sprintf("%d of %d", r.points, len(r.words))}}
}
