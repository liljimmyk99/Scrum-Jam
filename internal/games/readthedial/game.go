// Package readthedial is the Read the Dial room game: one player knows where a
// hidden target sits between two opposites and gives a clue; the rest place
// their markers and the middle of them is the team's guess. Co-op scoring.
package readthedial

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

func init() { rooms.Register(Game{}) }

// The shape of a round.
const (
	Turns      = 4
	ClueTime   = 60 * time.Second
	GuessTime  = 60 * time.Second
	RevealTime = 20 * time.Second
	MaxClue    = 60
	DialMax    = 100
)

// The phases of a turn.
const (
	phaseClue   = "clue"
	phaseGuess  = "guess"
	phaseReveal = "reveal"
)

// points scores a guess that is off by distance.
func points(distance int) int {
	switch {
	case distance <= 5:
		return 4
	case distance <= 12:
		return 3
	case distance <= 20:
		return 2
	}
	return 0
}

// median is the middle of values, halves rounded up.
func median(values []int) int {
	s := slices.Sorted(slices.Values(values))
	return (s[(len(s)-1)/2] + s[len(s)/2] + 1) / 2
}

// Game implements rooms.Game.
type Game struct{}

// Info implements rooms.Game.
func (Game) Info() rooms.Info {
	return rooms.Info{
		Slug:  "read-the-dial",
		Title: "Read the Dial",
		Blurb: "One clue, two opposites, one hidden spot. Can the team find it?",
		HowTo: []string{
			"One player sees a hidden target between two opposites and types a short clue. No numbers.",
			"Everyone else drags their own marker. The team guess is the middle of the group.",
			"Score together: 4 points within 5, 3 within 12, 2 within 20.",
		},
		MinPlayers: rooms.MinPlayers,
	}
}

// NewRound implements rooms.Game.
func (Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	r := &round{players: players, env: env}
	for _, i := range env.Rand.Perm(len(scales))[:Turns] {
		r.scales = append(r.scales, scales[i])
	}
	r.open()
	return r, nil
}

type round struct {
	players []rooms.Player
	env     rooms.Env
	scales  []scale
	at      int // the current turn
	done    bool

	phase      string
	giver      int // index into players
	handedOver bool
	deadline   time.Time
	target     int
	clue       string
	markers    map[string]int  // by player id
	happy      map[string]bool // by player id
	guess      *int            // once revealed; nil if nobody placed a marker
	skipped    bool            // nobody gave a clue
	team       int             // points so far
	best       struct {        // the closest read, for the highlights
		found    bool
		distance int
		giver    string
		clue     string
	}
}

// open starts the current turn.
func (r *round) open() {
	r.giver = r.at % len(r.players)
	r.handedOver, r.skipped = false, false
	r.clue, r.guess = "", nil
	r.markers, r.happy = map[string]int{}, map[string]bool{}
	r.askForClue()
}

// askForClue gives the current clue-giver a fresh target and the full time.
func (r *round) askForClue() {
	r.phase = phaseClue
	r.target = r.env.Rand.IntN(DialMax + 1)
	r.deadline = r.env.Now().Add(ClueTime)
}

// handOver passes the turn to the next connected player, once a turn; after
// that, or with nobody to take it, the turn is skipped.
func (r *round) handOver(connected []string) {
	if !r.handedOver {
		for step := 1; step < len(r.players); step++ {
			next := (r.giver + step) % len(r.players)
			if slices.Contains(connected, r.players[next].ID) {
				r.giver, r.handedOver = next, true
				r.askForClue() // the old target has been seen
				return
			}
		}
	}
	r.skipped = true
	r.reveal()
}

func (r *round) guessValue() *int {
	if len(r.markers) == 0 {
		return nil
	}
	values := make([]int, 0, len(r.markers))
	for _, v := range r.markers {
		values = append(values, v)
	}
	m := median(values)
	return &m
}

func (r *round) reveal() {
	r.phase = phaseReveal
	r.deadline = r.env.Now().Add(RevealTime)
	r.guess = r.guessValue()
	if r.guess == nil {
		return
	}
	d := max(*r.guess-r.target, r.target-*r.guess)
	r.team += points(d)
	if !r.best.found || d < r.best.distance {
		r.best.found, r.best.distance = true, d
		r.best.giver, r.best.clue = r.players[r.giver].ID, r.clue
	}
}

// next moves on from a reveal.
func (r *round) next() {
	if r.at+1 >= Turns {
		r.done = true
		return
	}
	r.at++
	r.open()
}

// Move takes, with turn the number shown (from 1):
//
//	{"turn":n,"clue":"..."}                the clue-giver, in the clue phase
//	{"turn":n,"marker":v}                  a guesser, in the guess phase
//	{"turn":n,"marker":v,"happy":true}     the same, and ready to lock
//	{"turn":n,"lock":true}                 a guesser, in the guess phase
//	{"turn":n,"next":true}                 anyone, after the reveal
func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Turn   int     `json:"turn"`
		Clue   *string `json:"clue"`
		Marker *int    `json:"marker"`
		Happy  bool    `json:"happy"`
		Lock   bool    `json:"lock"`
		Next   bool    `json:"next"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil {
		return rooms.ErrInvalidMove
	}
	kinds, want := 0, ""
	if m.Clue != nil {
		kinds, want = kinds+1, phaseClue
	}
	if m.Marker != nil {
		kinds, want = kinds+1, phaseGuess
	}
	if m.Lock {
		kinds, want = kinds+1, phaseGuess
	}
	if m.Next {
		kinds, want = kinds+1, phaseReveal
	}
	if kinds != 1 || (m.Happy && m.Marker == nil) {
		return rooms.ErrInvalidMove
	}
	if r.done || m.Turn != r.at+1 || r.phase != want {
		return rooms.Error("too_late")
	}
	giver := id == r.players[r.giver].ID
	switch {
	case m.Next:
		r.next()
	case m.Clue != nil:
		if !giver {
			return rooms.Error("not_clue_giver")
		}
		clue, err := rooms.CleanText(*m.Clue, MaxClue)
		if err != nil {
			return err
		}
		r.clue, r.phase = clue, phaseGuess
		r.deadline = r.env.Now().Add(GuessTime)
	case giver:
		return rooms.Error("clue_giver_waits")
	case m.Lock:
		if len(r.markers) == 0 {
			return rooms.Error("no_markers")
		}
		r.reveal()
	default:
		v := *m.Marker
		if v < 0 || v > DialMax {
			return rooms.ErrInvalidMove
		}
		if old, ok := r.markers[id]; !ok || old != v {
			delete(r.happy, id) // moving means thinking again
		}
		r.markers[id] = v
		if m.Happy {
			r.happy[id] = true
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
	giver := r.players[r.giver].ID
	switch r.phase {
	case phaseClue:
		if over || !slices.Contains(connected, giver) {
			r.handOver(connected)
			return true
		}
	case phaseGuess:
		waiting := slices.ContainsFunc(connected, func(id string) bool {
			return id != giver && !r.happy[id]
		})
		if over || !waiting {
			r.reveal()
			return true
		}
	default:
		if over {
			r.next()
			return true
		}
	}
	return false
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.done }

type person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type marker struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value int    `json:"value"`
	Happy bool   `json:"happy"`
}

type view struct {
	Turn        int       `json:"turn"`
	Total       int       `json:"total"`
	Phase       string    `json:"phase"`
	Pair        [2]string `json:"pair"`
	ClueGiver   person    `json:"clueGiver"`
	Role        string    `json:"role"` // "giver", "guesser" or "watcher"
	HandedOver  bool      `json:"handedOver"`
	SecondsLeft int       `json:"secondsLeft"`
	Clue        string    `json:"clue,omitempty"`
	Target      *int      `json:"target,omitempty"` // the giver's until revealed
	Markers     []marker  `json:"markers"`          // in join order
	Guess       *int      `json:"guess"`            // the middle of the markers
	Points      *int      `json:"points,omitempty"` // of this turn, once revealed
	Skipped     bool      `json:"skipped"`
	TeamPoints  int       `json:"teamPoints"`
}

// View implements rooms.Round.
func (r *round) View(id string) any {
	g := r.players[r.giver]
	v := view{
		Turn: r.at + 1, Total: Turns, Phase: r.phase, Pair: r.scales[r.at],
		ClueGiver: person{g.ID, g.Name}, Role: "watcher", HandedOver: r.handedOver,
		SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline),
		Clue:        r.clue, Markers: []marker{}, Skipped: r.skipped, TeamPoints: r.team,
	}
	if slices.ContainsFunc(r.players, func(p rooms.Player) bool { return p.ID == id }) {
		v.Role = "guesser"
		if id == g.ID {
			v.Role = "giver"
		}
	}
	revealed := r.phase == phaseReveal
	if revealed || v.Role == "giver" {
		target := r.target
		v.Target = &target
	}
	for _, p := range r.players {
		if at, ok := r.markers[p.ID]; ok {
			v.Markers = append(v.Markers, marker{p.ID, p.Name, at, r.happy[p.ID]})
		}
	}
	v.Guess = r.guessValue()
	if revealed {
		got := 0
		if v.Guess != nil {
			got = points(max(*v.Guess-r.target, r.target-*v.Guess))
		}
		v.Points = &got
	}
	return v
}

// Scores implements rooms.Round: the team's points, for every player.
func (r *round) Scores() []rooms.Score {
	out := make([]rooms.Score, len(r.players))
	for i, p := range r.players {
		out[i] = rooms.Score{PlayerID: p.ID, Points: r.team}
	}
	return out
}

// Highlights implements rooms.Round.
func (r *round) Highlights() []rooms.Highlight {
	out := []rooms.Highlight{{Label: "Team score", Text: fmt.Sprintf("%d of %d", r.team, Turns*points(0))}}
	if r.best.found {
		out = append(out, rooms.Highlight{
			Label: "Closest read", PlayerID: r.best.giver,
			Text: fmt.Sprintf("%s (%d off)", r.best.clue, r.best.distance),
		})
	}
	return out
}
