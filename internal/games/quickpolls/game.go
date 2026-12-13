// Package quickpolls is the Quick Polls room game: five this-or-that polls.
// Votes stay hidden until everyone is in, and siding with the majority scores.
package quickpolls

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

func init() { rooms.Register(Game{}) }

// The shape of a round.
const (
	PollsPerRound = 5
	VoteTime      = 45 * time.Second
	RevealTime    = 15 * time.Second
	MajorityScore = 10
)

// Game implements rooms.Game.
type Game struct{}

// Info implements rooms.Game.
func (Game) Info() rooms.Info {
	return rooms.Info{
		Slug:  "quick-polls",
		Title: "Quick Polls",
		Blurb: "Five this-or-that questions. Vote, then see how the team splits.",
		HowTo: []string{
			"Everyone picks a side. Votes stay hidden until all are in.",
			"You can change your vote until the reveal.",
			"Score 10 each time you side with the majority.",
		},
		MinPlayers: rooms.MinPlayers,
	}
}

// NewRound implements rooms.Game.
func (Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	r := &round{players: players, env: env, scores: map[string]int{}}
	for _, i := range env.Rand.Perm(len(polls))[:PollsPerRound] {
		r.polls = append(r.polls, polls[i])
	}
	r.open()
	return r, nil
}

type round struct {
	players  []rooms.Player
	env      rooms.Env
	polls    []poll
	at       int // the current poll
	revealed bool
	done     bool
	deadline time.Time
	votes    map[string]int // of the current poll: 0 or 1 by player id
	scores   map[string]int
	split    struct { // the closest vote so far, for the highlights
		question string
		margin   int
	}
}

// open starts voting on the current poll.
func (r *round) open() {
	r.revealed, r.votes = false, map[string]int{}
	r.deadline = r.env.Now().Add(VoteTime)
}

func (r *round) tally() (counts [2]int) {
	for _, v := range r.votes {
		counts[v]++
	}
	return counts
}

func (r *round) reveal() {
	r.revealed = true
	r.deadline = r.env.Now().Add(RevealTime)
	n := r.tally()
	for id, v := range r.votes {
		if n[v] >= n[1-v] {
			r.scores[id] += MajorityScore
		}
	}
	margin := max(n[0]-n[1], n[1]-n[0])
	if n[0] > 0 && n[1] > 0 && (r.split.question == "" || margin < r.split.margin) {
		r.split.question, r.split.margin = r.polls[r.at].question(), margin
	}
}

// next moves on from a reveal.
func (r *round) next() {
	if r.at+1 >= len(r.polls) {
		r.done = true
		return
	}
	r.at++
	r.open()
}

// Move takes {"poll":n,"vote":0|1} while voting and {"poll":n,"next":true}
// after the reveal; poll is the number shown, from 1.
func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Poll int  `json:"poll"`
		Vote *int `json:"vote"`
		Next bool `json:"next"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil || (m.Vote == nil) != m.Next {
		return rooms.ErrInvalidMove
	}
	if r.done || m.Poll != r.at+1 || r.revealed != m.Next {
		return rooms.Error("too_late")
	}
	if m.Next {
		r.next()
		return nil
	}
	if *m.Vote != 0 && *m.Vote != 1 {
		return rooms.ErrInvalidMove
	}
	r.votes[id] = *m.Vote
	return nil
}

// Advance implements rooms.Advancer.
func (r *round) Advance(connected []string) bool {
	if r.done {
		return false
	}
	over := !r.env.Now().Before(r.deadline)
	if r.revealed {
		if over {
			r.next()
		}
		return over
	}
	waiting := slices.ContainsFunc(connected, func(id string) bool {
		_, voted := r.votes[id]
		return !voted
	})
	if over || !waiting {
		r.reveal()
		return true
	}
	return false
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.done }

type voter struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type view struct {
	Poll        int       `json:"poll"`
	Total       int       `json:"total"`
	Question    string    `json:"question"`
	Options     [2]string `json:"options"`
	Revealed    bool      `json:"revealed"`
	SecondsLeft int       `json:"secondsLeft"`
	VotesIn     int       `json:"votesIn"`
	Voters      int       `json:"voters"`
	YourVote    *int      `json:"yourVote"`
	Results     [][]voter `json:"results,omitempty"` // by option, once revealed
}

// View implements rooms.Round.
func (r *round) View(id string) any {
	p := r.polls[r.at]
	v := view{
		Poll: r.at + 1, Total: len(r.polls), Question: p.question(), Options: p,
		Revealed: r.revealed, SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline),
		VotesIn: len(r.votes), Voters: len(r.players),
	}
	if mine, ok := r.votes[id]; ok {
		v.YourVote = &mine
	}
	if r.revealed {
		v.Results = [][]voter{{}, {}}
		for _, pl := range r.players {
			if at, ok := r.votes[pl.ID]; ok {
				v.Results[at] = append(v.Results[at], voter{pl.ID, pl.Name})
			}
		}
	}
	return v
}

// Scores implements rooms.Round.
func (r *round) Scores() []rooms.Score {
	out := make([]rooms.Score, len(r.players))
	for i, p := range r.players {
		out[i] = rooms.Score{PlayerID: p.ID, Points: r.scores[p.ID]}
	}
	return out
}

// Highlights implements rooms.Round.
func (r *round) Highlights() []rooms.Highlight {
	if r.split.question == "" {
		return nil
	}
	return []rooms.Highlight{{Label: "Most divisive", Text: r.split.question}}
}
