// Package quicktrivia is the Quick Trivia room game: five multiple-choice
// questions against the clock. The answer is sent only at the reveal, and a
// faster correct answer scores more.
package quicktrivia

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

func init() { rooms.Register(Game{}) }

// The shape of a round.
const (
	QuestionsPerRound = 5
	AnswerTime        = 20 * time.Second
	RevealTime        = 6 * time.Second
	CorrectScore      = 50 // for any correct answer
	SpeedScore        = 50 // on top, in proportion to the time left
)

// Game implements rooms.Game.
type Game struct{}

// Info implements rooms.Game.
func (Game) Info() rooms.Info {
	return rooms.Info{
		Slug:  "quick-trivia",
		Title: "Quick Trivia",
		Blurb: "Five questions, four choices each. Answer fast to score more.",
		HowTo: []string{
			"Everyone answers on their own screen. You have 20 seconds a question.",
			"Your first answer is locked in.",
			"Score 50 for a correct answer, plus up to 50 for speed.",
		},
		MinPlayers: rooms.MinPlayers,
	}
}

// NewRound implements rooms.Game.
func (Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	r := &round{players: players, env: env, scores: map[string]int{}}
	for _, i := range env.Rand.Perm(len(questions))[:QuestionsPerRound] {
		q := questions[i]
		a := asked{text: q.text}
		for to, from := range env.Rand.Perm(len(q.options)) {
			a.options[to] = q.options[from]
			if from == 0 {
				a.correct = to
			}
		}
		r.asked = append(r.asked, a)
	}
	r.open()
	return r, nil
}

// asked is a question as this round shows it, with its options shuffled.
type asked struct {
	text    string
	options [4]string
	correct int
}

type answer struct {
	option int
	left   time.Duration // on the clock when it arrived
}

type round struct {
	players  []rooms.Player
	env      rooms.Env
	asked    []asked
	at       int // the current question
	revealed bool
	done     bool
	deadline time.Time
	answers  map[string]answer // to the current question, by player id
	scores   map[string]int    // of the revealed questions only
	fastest  struct {          // the quickest correct answer, for the highlights
		id   string
		took time.Duration
	}
}

// open starts the clock on the current question.
func (r *round) open() {
	r.revealed, r.answers = false, map[string]answer{}
	r.deadline = r.env.Now().Add(AnswerTime)
}

// points is what an answer to the current question is worth.
func (r *round) points(a answer) int {
	if a.option != r.asked[r.at].correct {
		return 0
	}
	return CorrectScore + int(SpeedScore*a.left/AnswerTime)
}

func (r *round) reveal() {
	r.revealed = true
	r.deadline = r.env.Now().Add(RevealTime)
	for _, p := range r.players { // in join order, so ties are stable
		a, ok := r.answers[p.ID]
		if !ok || a.option != r.asked[r.at].correct {
			continue
		}
		r.scores[p.ID] += r.points(a)
		if took := AnswerTime - a.left; r.fastest.id == "" || took < r.fastest.took {
			r.fastest.id, r.fastest.took = p.ID, took
		}
	}
}

// Move takes {"question":n,"answer":0..3}; question is the number shown, from
// 1. The first answer stands.
func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Question int  `json:"question"`
		Answer   *int `json:"answer"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil || m.Answer == nil ||
		*m.Answer < 0 || *m.Answer >= len(r.asked[r.at].options) {
		return rooms.ErrInvalidMove
	}
	left := r.deadline.Sub(r.env.Now())
	if r.done || r.revealed || m.Question != r.at+1 || left <= 0 {
		return rooms.Error("too_late")
	}
	if _, ok := r.answers[id]; ok {
		return rooms.Error("already_answered")
	}
	r.answers[id] = answer{*m.Answer, left}
	return nil
}

// Advance implements rooms.Advancer.
func (r *round) Advance(connected []string) bool {
	if r.done {
		return false
	}
	over := !r.env.Now().Before(r.deadline)
	if r.revealed {
		if !over {
			return false
		}
		if r.at+1 >= len(r.asked) {
			r.done = true
		} else {
			r.at++
			r.open()
		}
		return true
	}
	waiting := slices.ContainsFunc(connected, func(id string) bool {
		_, ok := r.answers[id]
		return !ok
	})
	if over || !waiting {
		r.reveal()
		return true
	}
	return false
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.done }

type standing struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Points int    `json:"points"`
}

type view struct {
	Number      int        `json:"number"`
	Total       int        `json:"total"`
	Question    string     `json:"question"`
	Options     [4]string  `json:"options"`
	Revealed    bool       `json:"revealed"`
	SecondsLeft int        `json:"secondsLeft"`
	Limit       int        `json:"limit"` // seconds to answer in
	Answered    int        `json:"answered"`
	Players     int        `json:"players"`
	YourAnswer  *int       `json:"yourAnswer"`
	Standings   []standing `json:"standings"`         // best first, as of the last reveal
	Correct     *int       `json:"correct,omitempty"` // once revealed
	Picks       []int      `json:"picks,omitempty"`   // answers per option, once revealed
	Gained      *int       `json:"gained,omitempty"`  // your points for this question, once revealed
}

// View implements rooms.Round.
func (r *round) View(id string) any {
	q := r.asked[r.at]
	v := view{
		Number: r.at + 1, Total: len(r.asked), Question: q.text, Options: q.options,
		Revealed: r.revealed, SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline),
		Limit: int(AnswerTime / time.Second), Answered: len(r.answers), Players: len(r.players),
	}
	mine, answered := r.answers[id]
	if answered {
		v.YourAnswer = &mine.option
	}
	for _, p := range r.players {
		v.Standings = append(v.Standings, standing{p.ID, p.Name, r.scores[p.ID]})
	}
	slices.SortStableFunc(v.Standings, func(a, b standing) int { return cmp.Compare(b.Points, a.Points) })
	if !r.revealed {
		return v
	}
	v.Correct = &q.correct
	v.Picks = make([]int, len(q.options))
	for _, a := range r.answers {
		v.Picks[a.option]++
	}
	if slices.ContainsFunc(r.players, func(p rooms.Player) bool { return p.ID == id }) {
		gained := 0
		if answered {
			gained = r.points(mine)
		}
		v.Gained = &gained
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
	if r.fastest.id == "" {
		return nil
	}
	return []rooms.Highlight{{
		Label: "Fastest correct answer", PlayerID: r.fastest.id,
		Text: fmt.Sprintf("%.1f s", r.fastest.took.Seconds()),
	}}
}
