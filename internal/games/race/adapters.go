package race

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/groupthewords"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheequation"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

// Status is where one player's race stands.
type Status string

// The statuses.
const (
	Playing Status = "playing"
	Solved  Status = "solved"
	Failed  Status = "failed" // out of tries or mistakes
)

// Played is the outcome of one accepted action.
type Played struct {
	// Reply is the player's whole board after it, as the game's page would
	// get it; it may hold the answer once Status is not Playing.
	Reply  any
	Status Status
	// Kept is the action as it joins the history; nil keeps it as sent.
	Kept json.RawMessage
}

// Adapter makes one daily game raceable. Every check is the game's own; an
// adapter only keeps the player's history on the server instead of in the
// browser.
type Adapter interface {
	Slug() string
	Title() string
	// Board is what a player sees before their first action: the daily
	// game's spoiler-free info. It also checks the puzzle.
	Board(raw json.RawMessage) (any, error)
	// Play checks action, a JSON value from the client, after history, the
	// player's earlier accepted actions. A refusal is a rooms.Error with the
	// game's code and must change nothing.
	Play(raw json.RawMessage, history []json.RawMessage, action json.RawMessage) (Played, error)
	// Answer is the solution as lines of text, for the reveal.
	Answer(raw json.RawMessage) ([]string, error)
}

// Adapters returns the raceable games, the default first.
func Adapters() []Adapter {
	return []Adapter{
		guessTheWord{},
		replay{
			game: mustLookup(guesstheequation.Name), field: "guesses",
			answer: func(raw json.RawMessage) ([]string, error) {
				var p struct{ Equation string }
				if err := json.Unmarshal(raw, &p); err != nil || p.Equation == "" {
					return nil, errBadPuzzle
				}
				return []string{strings.NewReplacer("*", "×", "/", "÷").Replace(p.Equation)}, nil
			},
		},
		replay{
			game: mustLookup(groupthewords.Name), field: "guesses",
			answer: func(raw json.RawMessage) ([]string, error) {
				var p struct{ Groups []groupthewords.Group }
				if err := json.Unmarshal(raw, &p); err != nil || len(p.Groups) == 0 {
					return nil, errBadPuzzle
				}
				var out []string
				for _, g := range p.Groups {
					out = append(out, g.Name+": "+strings.Join(g.Words, ", "))
				}
				return out, nil
			},
		},
	}
}

var errBadPuzzle = errors.New("race: bad puzzle file")

func mustLookup(slug string) games.Game {
	g, ok := games.Lookup(slug)
	if !ok {
		panic("race: game not registered: " + slug)
	}
	return g
}

// replay adapts a games.Game whose move body is {field: [every action so
// far]} and whose reply has a "status" of playing, won or lost: the game
// replays the history it is sent, so the server can send it the stored one.
type replay struct {
	game   games.Game
	field  string
	answer func(json.RawMessage) ([]string, error)
}

func (a replay) Slug() string                           { return a.game.Name() }
func (a replay) Title() string                          { return a.game.Title() }
func (a replay) Board(raw json.RawMessage) (any, error) { return a.game.Info(raw) }

func (a replay) Answer(raw json.RawMessage) ([]string, error) {
	if err := a.game.Validate(raw); err != nil {
		return nil, err
	}
	return a.answer(raw)
}

func (a replay) Play(raw json.RawMessage, history []json.RawMessage, action json.RawMessage) (Played, error) {
	actions := append(append([]json.RawMessage{}, history...), action)
	body, err := json.Marshal(map[string][]json.RawMessage{a.field: actions})
	if err != nil {
		return Played{}, rooms.ErrInvalidMove
	}
	reply, err := a.game.Move(raw, body)
	var rejected *games.Rejected
	if errors.As(err, &rejected) {
		return Played{}, rooms.Error(rejected.Code) // a fixed code, never input
	}
	if err != nil {
		return Played{}, err
	}
	b, err := json.Marshal(reply)
	if err != nil {
		return Played{}, err
	}
	var head struct{ Status string }
	if err := json.Unmarshal(b, &head); err != nil {
		return Played{}, err
	}
	status, ok := map[string]Status{"playing": Playing, "won": Solved, "lost": Failed}[head.Status]
	if !ok {
		return Played{}, fmt.Errorf("race: %s: unknown status", a.game.Name())
	}
	return Played{Reply: json.RawMessage(b), Status: status}, nil
}

// guessTheWord adapts Guess the Word, which predates games.Game: its rules
// are the exported Score and CheckGuess. An action is a guess, "CRANE".
type guessTheWord struct{}

type gtwBoard struct {
	Length      int `json:"length"`
	MaxAttempts int `json:"maxAttempts"`
}

type gtwReply struct {
	Results [][guesstheword.WordLength]guesstheword.Result `json:"results"`
	Answer  string                                         `json:"answer,omitempty"` // once over
}

func (guessTheWord) Slug() string  { return guesstheword.Game }
func (guessTheWord) Title() string { return "Guess the Word" }

func (guessTheWord) Board(raw json.RawMessage) (any, error) {
	if _, err := guesstheword.ParsePuzzle(raw); err != nil {
		return nil, err
	}
	return gtwBoard{Length: guesstheword.WordLength, MaxAttempts: guesstheword.MaxAttempts}, nil
}

func (guessTheWord) Answer(raw json.RawMessage) ([]string, error) {
	p, err := guesstheword.ParsePuzzle(raw)
	if err != nil {
		return nil, err
	}
	return []string{p.Answer}, nil
}

func (guessTheWord) Play(raw json.RawMessage, history []json.RawMessage, action json.RawMessage) (Played, error) {
	p, err := guesstheword.ParsePuzzle(raw)
	if err != nil {
		return Played{}, err
	}
	var guess string
	if err := rooms.DecodeStrict(action, &guess); err != nil {
		return Played{}, rooms.ErrInvalidMove
	}
	if len(history) >= guesstheword.MaxAttempts {
		return Played{}, rooms.Error("game_over")
	}
	guess, err = guesstheword.CheckGuess(guess)
	switch {
	case errors.Is(err, guesstheword.ErrNotInList):
		return Played{}, rooms.Error("not_in_word_list")
	case err != nil:
		return Played{}, rooms.Error("invalid_guess")
	}
	kept, _ := json.Marshal(guess)
	out := Played{Status: Playing, Kept: kept}
	var reply gtwReply
	for _, h := range append(append([]json.RawMessage{}, history...), kept) {
		var g string
		if err := json.Unmarshal(h, &g); err != nil {
			return Played{}, err
		}
		g, err := guesstheword.NormalizeGuess(g)
		if err != nil {
			return Played{}, err
		}
		res := guesstheword.Score(p.Answer, g)
		reply.Results = append(reply.Results, res)
		if guesstheword.Solved(res) {
			out.Status = Solved
		}
	}
	if out.Status == Playing && len(reply.Results) == guesstheword.MaxAttempts {
		out.Status = Failed
	}
	if out.Status != Playing {
		reply.Answer = p.Answer
	}
	out.Reply = reply
	return out, nil
}

// compact is action without insignificant spaces, as it is kept.
func compact(action json.RawMessage) (json.RawMessage, error) {
	var b bytes.Buffer
	if err := json.Compact(&b, action); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
