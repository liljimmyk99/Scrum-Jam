// Package vote is Team vote mode, a room game: the team plays one daily
// puzzle on one shared board, a turn at a time. Each turn every player sends
// a guess from their own device; the most common one is played.
//
// The host picks the daily game, the day (today or a past day, as the archive
// allows) and the time per turn. A guess is checked with the daily game's own
// rules (see daily.Adapter) against the shared board before it counts, so
// only legal moves are tallied. A turn closes once every connected player has
// voted or its time is up. The guess with the most votes is played; a tie goes
// to the guess whose earliest vote still standing came first. While a turn is
// open everyone sees each guess and its count and who has voted, but not who
// voted for what; that is shown once the turn closes. The answer is only in
// the board the game sends once the puzzle is over, and in the reveal.
//
// It needs the puzzle files, so it is not registered from init: the server
// adds New(...) to the room games when it has puzzles.
package vote

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/daily"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

// Slug is the room game's slug.
const Slug = "vote"

// The shape of a vote.
const (
	DefaultSeconds = 30
	RevealTime     = 10 * time.Second // the answer, before results
	MaxIdleTurns   = 3                // turns in a row without a vote end the game
	SolvedScore    = 50               // for everyone, when the team solves it
	InTuneScore    = 10               // for each turn your guess was the one played
)

// Seconds are the turn times the host may pick.
var Seconds = []int{20, 30, 60}

// Game implements rooms.Configured.
type Game struct {
	puzzles  daily.Puzzles
	today    func() string // YYYY-MM-DD in the server's time zone
	adapters []daily.Adapter
}

// New returns the vote game over the puzzles; today says which day it is.
func New(p daily.Puzzles, today func() string) *Game {
	return &Game{puzzles: p, today: today, adapters: daily.Adapters()}
}

type setup struct {
	Games          []daily.Choice `json:"games"`
	Seconds        []int          `json:"seconds"`
	DefaultSeconds int            `json:"defaultSeconds"`
}

// Info implements rooms.Game.
func (g *Game) Info() rooms.Info {
	return rooms.Info{
		Slug:  Slug,
		Title: "Team Vote",
		Blurb: "One daily puzzle, one shared board. Everyone votes on each guess and the favourite is played.",
		HowTo: []string{
			"The host picks a daily game, the day and the time for each turn.",
			"Each turn, everyone sends a guess from their own screen. You can change it until the turn closes.",
			"When everyone has voted or time is up, the guess with the most votes is played. A tie goes to the guess suggested first.",
			"Everyone scores 50 if the team solves it, plus 10 for each turn their guess was the one played.",
		},
		MinPlayers: rooms.MinPlayers,
		Setup:      setup{Games: daily.Choices(g.adapters), Seconds: Seconds, DefaultSeconds: DefaultSeconds},
	}
}

type options struct {
	Game    string `json:"game"`
	Date    string `json:"date"` // "" for today
	Seconds int    `json:"seconds"`
}

// NewRound implements rooms.Game: today's puzzle of the first game, with the
// default turn time.
func (g *Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	return g.NewConfiguredRound(players, env, nil)
}

// NewConfiguredRound implements rooms.Configured. options is
// {"game":slug,"date":"YYYY-MM-DD","seconds":n}; each may be left out for the
// default (the first game, today, DefaultSeconds).
func (g *Game) NewConfiguredRound(players []rooms.Player, env rooms.Env, raw json.RawMessage) (rooms.Round, error) {
	o := options{Seconds: DefaultSeconds}
	if len(raw) > 0 {
		if err := rooms.DecodeStrict(raw, &o); err != nil {
			return nil, daily.ErrInvalidOptions
		}
	}
	if !slices.Contains(Seconds, o.Seconds) {
		return nil, daily.ErrInvalidOptions
	}
	p, err := daily.Pick(g.adapters, g.puzzles, g.today(), o.Game, o.Date)
	if err != nil {
		return nil, err
	}
	turn := time.Duration(o.Seconds) * time.Second
	return &round{
		Picked: p, players: players, env: env, turnTime: turn,
		turn: 1, deadline: env.Now().Add(turn), status: daily.Playing,
		ballots: map[string]ballot{},
	}, nil
}

// ballot is one player's vote this turn.
type ballot struct {
	action json.RawMessage // as the adapter keeps it, so equal guesses are equal bytes
	seq    int             // when it was cast: lower is earlier
}

// Option is one guess in a tally.
type Option struct {
	Action json.RawMessage `json:"action"`
	Count  int             `json:"count"`
	// Voters are the seat ids, in join order, once the turn has closed.
	Voters []string `json:"voters,omitempty"`
	first  int      // the earliest seq among its votes
	by     string   // who cast that vote
}

// Turn is a closed turn.
type Turn struct {
	Turn    int             `json:"turn"`
	Played  json.RawMessage `json:"played,omitempty"` // absent when nobody voted
	By      string          `json:"by,omitempty"`     // whose vote for it came first
	Tie     bool            `json:"tie"`              // another guess had as many votes
	Options []Option        `json:"options"`          // most votes first
}

type round struct {
	daily.Picked
	players  []rooms.Player
	env      rooms.Env
	turnTime time.Duration
	turn     int       // 1-based
	deadline time.Time // of the turn, or of the reveal once over
	history  []json.RawMessage
	reply    json.RawMessage // the shared board after the last played guess
	status   daily.Status
	stalled  bool // ended after MaxIdleTurns turns without a vote
	ballots  map[string]ballot
	seq      int
	idle     int
	turns    []Turn
	over     bool // the reveal is showing
	done     bool
}

// Move takes {"turn":n,"action":value}; the value is the daily game's, for
// example a guess. A vote may be changed until the turn closes. A guess
// already on the board is refused.
func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Turn   int             `json:"turn"`
		Action json.RawMessage `json:"action"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil || len(m.Action) == 0 {
		return rooms.ErrInvalidMove
	}
	action, err := daily.Compact(m.Action)
	if err != nil {
		return rooms.ErrInvalidMove
	}
	if r.over || !r.env.Now().Before(r.deadline) {
		return rooms.Error("too_late")
	}
	if m.Turn != r.turn {
		return rooms.Error("wrong_turn")
	}
	played, err := r.Adapter.Play(r.Puzzle, r.history, action)
	if err != nil {
		return err
	}
	// Some games (Guess the Word) let a player repeat a guess; the team
	// never needs to, so a vote for one already played would waste a try.
	if slices.ContainsFunc(r.history, func(h json.RawMessage) bool { return bytes.Equal(h, played.Kept) }) {
		return rooms.Error("already_guessed")
	}
	if old, ok := r.ballots[id]; ok && bytes.Equal(old.action, played.Kept) {
		return nil // the same vote keeps its place
	}
	r.seq++
	r.ballots[id] = ballot{action: played.Kept, seq: r.seq}
	return nil
}

// tally groups this turn's ballots, most votes first, then the earliest.
func (r *round) tally() []Option {
	var out []Option
	for _, p := range r.players {
		b, ok := r.ballots[p.ID]
		if !ok {
			continue
		}
		i := slices.IndexFunc(out, func(o Option) bool { return bytes.Equal(o.Action, b.action) })
		if i < 0 {
			out = append(out, Option{Action: b.action, first: b.seq, by: p.ID})
			i = len(out) - 1
		}
		o := &out[i]
		o.Count++
		o.Voters = append(o.Voters, p.ID)
		if b.seq < o.first {
			o.first, o.by = b.seq, p.ID
		}
	}
	slices.SortFunc(out, func(a, b Option) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.first, b.first)
	})
	return out
}

// Advance implements rooms.Advancer: a turn closes when every connected player
// has voted or its time is up; the reveal then shows for RevealTime.
func (r *round) Advance(connected []string) bool {
	now := r.env.Now()
	switch {
	case r.done:
		return false
	case r.over:
		if now.Before(r.deadline) {
			return false
		}
		r.done = true
		return true
	}
	allIn := len(r.ballots) > 0 && !slices.ContainsFunc(connected, func(id string) bool {
		_, ok := r.ballots[id]
		return !ok
	})
	if !allIn && now.Before(r.deadline) {
		return false
	}
	r.close(now)
	return true
}

// close plays the winning guess of the turn and opens the next one.
func (r *round) close(now time.Time) {
	options := r.tally()
	t := Turn{Turn: r.turn, Options: options}
	if len(options) == 0 {
		r.idle++
		r.stalled = r.idle >= MaxIdleTurns
	} else {
		r.idle = 0
		win := options[0]
		t.By, t.Tie = win.by, len(options) > 1 && options[1].Count == win.Count
		// It was legal against this history when cast, and the history has
		// not changed since, so this cannot fail; if it does, skip the turn.
		if played, err := r.Adapter.Play(r.Puzzle, r.history, win.Action); err == nil {
			if reply, err := json.Marshal(played.Reply); err == nil {
				t.Played = played.Kept
				r.history = append(r.history, played.Kept)
				r.reply, r.status = reply, played.Status
			}
		}
	}
	r.turns = append(r.turns, t)
	r.ballots = map[string]ballot{}
	if r.status != daily.Playing || r.stalled {
		if r.stalled {
			r.status = daily.Failed
		}
		r.over, r.deadline = true, now.Add(RevealTime)
		return
	}
	r.turn++
	r.deadline = now.Add(r.turnTime)
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.done }

type board struct {
	Actions []json.RawMessage `json:"actions"`
	Reply   json.RawMessage   `json:"reply"` // null before the first played guess
	Status  daily.Status      `json:"status"`
}

type yours struct {
	Vote json.RawMessage `json:"vote"` // null until you vote this turn
}

type view struct {
	Game        string      `json:"game"`
	Title       string      `json:"title"`
	Date        string      `json:"date"`
	Today       bool        `json:"today"`
	Board       any         `json:"board"`
	TurnSeconds int         `json:"turnSeconds"`
	Turn        int         `json:"turn"`
	SecondsLeft int         `json:"secondsLeft"`
	Over        bool        `json:"over"`
	Stalled     bool        `json:"stalled,omitempty"`
	Team        board       `json:"team"`
	Tally       []tallyLine `json:"tally"` // this turn, without names
	Voted       []string    `json:"voted"` // seat ids that have voted this turn, in join order
	Last        *Turn       `json:"last,omitempty"`
	You         *yours      `json:"you,omitempty"`    // players of the round only
	Answer      []string    `json:"answer,omitempty"` // at the reveal
}

type tallyLine struct {
	Action json.RawMessage `json:"action"`
	Count  int             `json:"count"`
}

// View implements rooms.Round. The open turn's tally names no one.
func (r *round) View(id string) any {
	v := view{
		Game: r.Adapter.Slug(), Title: r.Adapter.Title(), Date: r.Date, Today: r.Today, Board: r.Board,
		TurnSeconds: int(r.turnTime / time.Second), Turn: r.turn,
		SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline), Over: r.over, Stalled: r.stalled,
		Team:  board{Actions: r.history, Reply: r.reply, Status: r.status},
		Tally: []tallyLine{}, Voted: []string{},
	}
	if v.Team.Actions == nil {
		v.Team.Actions = []json.RawMessage{}
	}
	if r.over {
		v.SecondsLeft = 0
		v.Answer = r.Answer
	} else {
		for _, o := range r.tally() {
			v.Tally = append(v.Tally, tallyLine{Action: o.Action, Count: o.Count})
		}
		for _, p := range r.players {
			if _, ok := r.ballots[p.ID]; ok {
				v.Voted = append(v.Voted, p.ID)
			}
		}
	}
	if n := len(r.turns); n > 0 {
		v.Last = &r.turns[n-1]
	}
	if slices.ContainsFunc(r.players, func(p rooms.Player) bool { return p.ID == id }) {
		v.You = &yours{}
		if b, ok := r.ballots[id]; ok {
			v.You.Vote = b.action
		}
	}
	return v
}

// inTune counts the turns in which id voted for the guess that was played.
func (r *round) inTune(id string) int {
	n := 0
	for _, t := range r.turns {
		if t.Played == nil {
			continue
		}
		if slices.ContainsFunc(t.Options, func(o Option) bool {
			return bytes.Equal(o.Action, t.Played) && slices.Contains(o.Voters, id)
		}) {
			n++
		}
	}
	return n
}

// Scores implements rooms.Round.
func (r *round) Scores() []rooms.Score {
	out := make([]rooms.Score, len(r.players))
	for i, p := range r.players {
		points := InTuneScore * r.inTune(p.ID)
		if r.status == daily.Solved {
			points += SolvedScore
		}
		out[i] = rooms.Score{PlayerID: p.ID, Points: points}
	}
	return out
}

// Highlights implements rooms.Round: how it ended, who suggested the last
// guess played, who was most in tune with the team, and the answer.
func (r *round) Highlights() []rooms.Highlight {
	var out []rooms.Highlight
	moves := len(r.history)
	switch {
	case r.status == daily.Solved:
		out = append(out, rooms.Highlight{Label: "Solved by the team", Text: plural(moves, "guess", "guesses")})
	case r.stalled:
		out = append(out, rooms.Highlight{Label: "Not solved", Text: "Nobody voted for three turns"})
	default:
		out = append(out, rooms.Highlight{Label: "Not solved", Text: plural(moves, "guess", "guesses")})
	}
	for i := len(r.turns) - 1; i >= 0; i-- {
		if t := r.turns[i]; t.Played != nil {
			label := "Last guess played"
			if r.status == daily.Solved {
				label = "Winning guess"
			}
			out = append(out, rooms.Highlight{Label: label, PlayerID: t.By, Text: ActionText(t.Played)})
			break
		}
	}
	best, bestN := "", 0
	for _, p := range r.players {
		if n := r.inTune(p.ID); n > bestN {
			best, bestN = p.ID, n
		}
	}
	if best != "" && moves > 1 {
		out = append(out, rooms.Highlight{Label: "Most in tune", PlayerID: best, Text: fmt.Sprintf("%d of %d turns", bestN, moves)})
	}
	for _, line := range r.Answer {
		out = append(out, rooms.Highlight{Label: "The answer", Text: line})
	}
	return out
}

// ActionText is a kept action as plain text: a guess (with × and ÷ for an
// equation's * and /), or a list of words joined by commas.
func ActionText(action json.RawMessage) string {
	var s string
	if json.Unmarshal(action, &s) == nil {
		return strings.NewReplacer("*", "×", "/", "÷").Replace(s)
	}
	var words []string
	if json.Unmarshal(action, &words) == nil {
		return strings.Join(words, ", ")
	}
	return ""
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
