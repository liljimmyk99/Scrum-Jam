// Package race is Race mode, a room game: everyone solves the same daily
// puzzle on their own device against the clock, with a live leaderboard.
//
// The host picks the daily game, the day (today or a past day, as the archive
// allows) and the time limit. Every action goes to the server, which checks it
// with the daily game's own rules (see Adapter) and keeps each player's
// history, so the answer reaches a player only once they have finished, and
// everyone at the reveal. The others only ever see each player's status,
// number of moves and time.
//
// It needs the puzzle files, so it is not registered from init: the server
// adds New(...) to the room games when it has puzzles.
package race

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

// Slug is the room game's slug.
const Slug = "race"

// The shape of a race.
const (
	DefaultMinutes = 5
	RevealTime     = 10 * time.Second // the final standings and answer, before results
	SolvedScore    = 50               // for solving at all
	SpeedScore     = 50               // on top, in proportion to the time left
)

// Minutes are the time limits the host may pick.
var Minutes = []int{3, 5, 10}

// Option error codes, sent to the host.
const (
	ErrInvalidOptions = rooms.Error("invalid_options")
	ErrNoPuzzle       = rooms.Error("no_puzzle") // none for that game and day, or a future day
)

// Puzzles is where the puzzle files come from (*puzzles.Loader).
type Puzzles interface {
	ForDate(game, date string) (json.RawMessage, error)
}

// Game implements rooms.Configured.
type Game struct {
	puzzles  Puzzles
	today    func() string // YYYY-MM-DD in the server's time zone
	adapters []Adapter
}

// New returns the race game over the puzzles; today says which day it is.
func New(p Puzzles, today func() string) *Game {
	return &Game{puzzles: p, today: today, adapters: Adapters()}
}

type choice struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type setup struct {
	Games          []choice `json:"games"`
	Minutes        []int    `json:"minutes"`
	DefaultMinutes int      `json:"defaultMinutes"`
}

// Info implements rooms.Game.
func (g *Game) Info() rooms.Info {
	s := setup{Minutes: Minutes, DefaultMinutes: DefaultMinutes}
	for _, a := range g.adapters {
		s.Games = append(s.Games, choice{a.Slug(), a.Title()})
	}
	return rooms.Info{
		Slug:  Slug,
		Title: "Race",
		Blurb: "Everyone solves the same daily puzzle on their own device. Fastest solve wins.",
		HowTo: []string{
			"The host picks a daily game, the day and the time limit.",
			"Everyone plays the same puzzle on their own screen. The board shows only your own guesses.",
			"The leaderboard shows who has finished, in how long and in how many moves.",
			"Score 50 for solving it, plus up to 50 for speed. The answer is shown at the end.",
		},
		MinPlayers: rooms.MinPlayers,
		Setup:      s,
	}
}

type options struct {
	Game    string `json:"game"`
	Date    string `json:"date"` // "" for today
	Minutes int    `json:"minutes"`
}

// NewRound implements rooms.Game: today's puzzle of the first game, with the
// default time limit.
func (g *Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	return g.NewConfiguredRound(players, env, nil)
}

// NewConfiguredRound implements rooms.Configured. options is
// {"game":slug,"date":"YYYY-MM-DD","minutes":n}; each may be left out for the
// default (the first game, today, DefaultMinutes).
func (g *Game) NewConfiguredRound(players []rooms.Player, env rooms.Env, raw json.RawMessage) (rooms.Round, error) {
	o := options{Game: g.adapters[0].Slug(), Minutes: DefaultMinutes}
	if len(raw) > 0 {
		if err := rooms.DecodeStrict(raw, &o); err != nil {
			return nil, ErrInvalidOptions
		}
	}
	i := slices.IndexFunc(g.adapters, func(a Adapter) bool { return a.Slug() == o.Game })
	if i < 0 || !slices.Contains(Minutes, o.Minutes) {
		return nil, ErrInvalidOptions
	}
	today := g.today()
	if o.Date == "" {
		o.Date = today
	}
	if !puzzles.ValidDate(o.Date) {
		return nil, ErrInvalidOptions
	}
	if o.Date > today { // ISO dates compare as strings; never a future answer
		return nil, ErrNoPuzzle
	}
	a := g.adapters[i]
	puzzle, err := g.puzzles.ForDate(a.Slug(), o.Date)
	if errors.Is(err, puzzles.ErrNotFound) {
		return nil, ErrNoPuzzle
	}
	if err != nil {
		return nil, err
	}
	board, err := a.Board(puzzle)
	if err != nil {
		return nil, err
	}
	answer, err := a.Answer(puzzle)
	if err != nil {
		return nil, err
	}
	now := env.Now()
	limit := time.Duration(o.Minutes) * time.Minute
	r := &round{
		adapter: a, puzzle: puzzle, date: o.Date, today: o.Date == today, board: board, answer: answer,
		players: players, env: env, started: now, limit: limit, deadline: now.Add(limit),
		racers: map[string]*racer{},
	}
	for _, p := range players {
		r.racers[p.ID] = &racer{status: Playing}
	}
	return r, nil
}

type racer struct {
	actions []json.RawMessage // accepted, in order
	reply   json.RawMessage   // the board after the last one
	status  Status
	took    time.Duration // from the start to finishing
}

type round struct {
	adapter  Adapter
	puzzle   json.RawMessage // never sent
	date     string
	today    bool // date was today when the race started
	board    any
	answer   []string // sent only to finished players and at the reveal
	players  []rooms.Player
	env      rooms.Env
	started  time.Time
	limit    time.Duration
	deadline time.Time
	racers   map[string]*racer
	over     bool // the reveal is showing
	done     bool
}

// Move takes {"action":value}; the value is the game's, for example a guess.
func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Action json.RawMessage `json:"action"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil || len(m.Action) == 0 {
		return rooms.ErrInvalidMove
	}
	action, err := compact(m.Action)
	if err != nil {
		return rooms.ErrInvalidMove
	}
	now := r.env.Now()
	if r.over || !now.Before(r.deadline) {
		return rooms.Error("too_late")
	}
	me := r.racers[id]
	if me.status != Playing {
		return rooms.Error("already_finished")
	}
	played, err := r.adapter.Play(r.puzzle, me.actions, action)
	if err != nil {
		return err
	}
	reply, err := json.Marshal(played.Reply)
	if err != nil {
		return err
	}
	if played.Kept != nil {
		action = played.Kept
	}
	me.actions = append(me.actions, action)
	me.reply, me.status = reply, played.Status
	if me.status != Playing {
		me.took = now.Sub(r.started)
	}
	return nil
}

// Advance implements rooms.Advancer: the race ends when time is up or every
// connected player has finished, and the reveal then shows for RevealTime.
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
	racing := slices.ContainsFunc(connected, func(id string) bool { return r.racers[id].status == Playing })
	if racing && now.Before(r.deadline) {
		return false
	}
	r.over, r.deadline = true, now.Add(RevealTime)
	return true
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.done }

type standing struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status Status `json:"status"`
	Moves  int    `json:"moves"`
	Ms     int64  `json:"ms,omitempty"` // time to finish
}

type yours struct {
	Actions []json.RawMessage `json:"actions"`
	Reply   json.RawMessage   `json:"reply"` // null before the first action
	Status  Status            `json:"status"`
}

type view struct {
	Game        string     `json:"game"`
	Title       string     `json:"title"`
	Date        string     `json:"date"`
	Today       bool       `json:"today"`
	Board       any        `json:"board"`
	Limit       int        `json:"limit"` // seconds
	SecondsLeft int        `json:"secondsLeft"`
	Over        bool       `json:"over"`
	Standings   []standing `json:"standings"`
	You         *yours     `json:"you,omitempty"`    // players of the round only
	Answer      []string   `json:"answer,omitempty"` // once you have finished, or at the reveal
}

// standings ranks solvers by time, then those still playing, then those who
// ran out, each in join order or time.
func (r *round) standings() []standing {
	out := make([]standing, 0, len(r.players))
	for _, p := range r.players {
		me := r.racers[p.ID]
		s := standing{ID: p.ID, Name: p.Name, Status: me.status, Moves: len(me.actions)}
		if me.status != Playing {
			s.Ms = me.took.Milliseconds()
		}
		out = append(out, s)
	}
	rank := map[Status]int{Solved: 0, Playing: 1, Failed: 2}
	slices.SortStableFunc(out, func(a, b standing) int {
		if c := cmp.Compare(rank[a.Status], rank[b.Status]); c != 0 {
			return c
		}
		return cmp.Compare(a.Ms, b.Ms)
	})
	return out
}

// View implements rooms.Round.
func (r *round) View(id string) any {
	v := view{
		Game: r.adapter.Slug(), Title: r.adapter.Title(), Date: r.date, Today: r.today, Board: r.board,
		Limit: int(r.limit / time.Second), SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline),
		Over: r.over, Standings: r.standings(),
	}
	if r.over {
		v.SecondsLeft = 0
	}
	me, playing := r.racers[id]
	if playing {
		v.You = &yours{Actions: me.actions, Reply: me.reply, Status: me.status}
		if v.You.Actions == nil {
			v.You.Actions = []json.RawMessage{}
		}
	}
	if r.over || (playing && me.status != Playing) {
		v.Answer = r.answer
	}
	return v
}

// points is what a player scored: something for solving, more for speed.
func (r *round) points(me *racer) int {
	if me.status != Solved {
		return 0
	}
	left := max(0, r.limit-me.took)
	return SolvedScore + int(SpeedScore*left/r.limit)
}

// Scores implements rooms.Round.
func (r *round) Scores() []rooms.Score {
	out := make([]rooms.Score, len(r.players))
	for i, p := range r.players {
		out[i] = rooms.Score{PlayerID: p.ID, Points: r.points(r.racers[p.ID])}
	}
	return out
}

// Highlights implements rooms.Round: the fastest solve, the fewest moves (with
// two solvers or more) and the answer.
func (r *round) Highlights() []rooms.Highlight {
	var out []rooms.Highlight
	var fastest, fewest *standing
	solvers := 0
	all := r.standings()
	for i := range all {
		s := &all[i]
		if s.Status != Solved {
			continue
		}
		solvers++
		if fastest == nil || s.Ms < fastest.Ms {
			fastest = s
		}
		if fewest == nil || s.Moves < fewest.Moves {
			fewest = s
		}
	}
	if fastest != nil {
		out = append(out, rooms.Highlight{Label: "Fastest solve", PlayerID: fastest.ID, Text: elapsed(fastest.Ms)})
	}
	if solvers > 1 {
		out = append(out, rooms.Highlight{Label: "Fewest moves", PlayerID: fewest.ID, Text: fmt.Sprint(fewest.Moves)})
	}
	for _, line := range r.answer {
		out = append(out, rooms.Highlight{Label: "The answer", Text: line})
	}
	return out
}

// elapsed is ms as m:ss.t.
func elapsed(ms int64) string {
	return fmt.Sprintf("%d:%02d.%d", ms/60000, ms/1000%60, ms/100%10)
}
