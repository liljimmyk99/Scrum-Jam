// Package categories is the Categories room game: one letter, five categories.
// Answers that match or miss the letter are cancelled, the players vote out the
// rest they do not accept, and what survives scores.
package categories

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

func init() { rooms.Register(Game{}) }

// The shape of a round.
const (
	CategoriesPerRound = 5
	MinPlayers         = 3
	MaxAnswer          = 40
	WriteTime          = 90 * time.Second
	JudgeTime          = 60 * time.Second
	ResultTime         = 20 * time.Second
	AnswerScore        = 10
)

// The phases; a move names one by its number, so a late one is refused.
const (
	turnWrite = iota + 1
	turnJudge
	turnResult
	turnOver
)

var phases = [...]string{turnWrite: "write", turnJudge: "judge", turnResult: "result", turnOver: "result"}

// What became of an answer.
const (
	statusOK         = "ok"
	statusMatch      = "match"
	statusLetter     = "letter"
	statusChallenged = "challenged"
)

const errTooLate = rooms.Error("too_late")

// Game implements rooms.Game.
type Game struct{}

// Info implements rooms.Game.
func (Game) Info() rooms.Info {
	return rooms.Info{
		Slug:  "categories",
		Title: "Categories",
		Blurb: "One letter, five categories. Write fast, and write what nobody else will.",
		HowTo: []string{
			"Fill in all five with answers that start with the letter.",
			"If someone else writes the same answer, neither of you scores.",
			"Challenge answers you do not buy. More than half of the others removes one.",
			"Score 10 for each answer that survives.",
		},
		MinPlayers: MinPlayers,
	}
}

// NewRound implements rooms.Game.
func (Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	r := &round{
		players: players, env: env, turn: turnWrite,
		letter:   string(letters[env.Rand.IntN(len(letters))]),
		deadline: env.Now().Add(WriteTime),
		answers:  map[string]*sheet{},
		ready:    map[string]bool{},
		scores:   map[string]int{},
	}
	for _, i := range env.Rand.Perm(len(categories))[:CategoriesPerRound] {
		r.categories = append(r.categories, categories[i])
	}
	for _, p := range players {
		r.answers[p.ID] = &sheet{}
	}
	return r, nil
}

// sheet is one player's answers, "" for none.
type sheet [CategoriesPerRound]string

// entry is one written answer, from judging on.
type entry struct {
	player     rooms.Player
	text       string
	status     string
	challenges map[string]bool // by the id of who challenges
}

type round struct {
	players    []rooms.Player
	env        rooms.Env
	letter     string
	categories []string
	turn       int
	deadline   time.Time
	answers    map[string]*sheet
	ready      map[string]bool // done writing, or confirmed their judging
	judged     [CategoriesPerRound][]*entry
	connected  []string // as of the last Advance
	scores     map[string]int
}

// Move takes, by turn:
//
//	1 {"turn":1,"answers":[five strings],"done":bool}
//	2 {"turn":2,"challenge":{"category":0-4,"player":id,"on":bool}}
//	2 {"turn":2,"confirm":bool}
//	3 {"turn":3,"next":true}
func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Turn      int      `json:"turn"`
		Answers   []string `json:"answers"`
		Done      *bool    `json:"done"`
		Challenge *struct {
			Category *int   `json:"category"`
			Player   string `json:"player"`
			On       *bool  `json:"on"`
		} `json:"challenge"`
		Confirm *bool `json:"confirm"`
		Next    bool  `json:"next"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil {
		return rooms.ErrInvalidMove
	}
	kinds, turn := 0, 0
	if m.Answers != nil || m.Done != nil {
		kinds, turn = kinds+1, turnWrite
	}
	if m.Challenge != nil {
		kinds, turn = kinds+1, turnJudge
	}
	if m.Confirm != nil {
		kinds, turn = kinds+1, turnJudge
	}
	if m.Next {
		kinds, turn = kinds+1, turnResult
	}
	if kinds != 1 {
		return rooms.ErrInvalidMove
	}
	if m.Turn != r.turn || turn != r.turn {
		return errTooLate
	}
	if _, playing := r.answers[id]; !playing {
		return rooms.ErrNotPlaying
	}
	switch {
	case m.Next:
		r.turn = turnOver
	case m.Confirm != nil:
		r.ready[id] = *m.Confirm
	case m.Challenge != nil:
		c := m.Challenge
		if c.Category == nil || c.On == nil || *c.Category < 0 || *c.Category >= CategoriesPerRound || c.Player == id {
			return rooms.ErrInvalidMove
		}
		at := slices.IndexFunc(r.judged[*c.Category], func(e *entry) bool {
			return e.player.ID == c.Player && e.status == statusOK
		})
		if at < 0 {
			return rooms.ErrInvalidMove
		}
		if e := r.judged[*c.Category][at]; *c.On {
			e.challenges[id] = true
		} else {
			delete(e.challenges, id)
		}
	default:
		if len(m.Answers) != CategoriesPerRound || m.Done == nil {
			return rooms.ErrInvalidMove
		}
		var s sheet
		for i, a := range m.Answers {
			clean, err := rooms.CleanText(a, MaxAnswer)
			// Nothing to show is an empty answer; too long is a bad move.
			if err != nil && utf8.RuneCountInString(strings.TrimSpace(a)) > MaxAnswer {
				return rooms.ErrInvalidMove
			}
			s[i] = clean
		}
		*r.answers[id] = s
		r.ready[id] = *m.Done
	}
	return nil
}

// judge ends writing: every answer is listed, and those that miss the letter or
// match another are cancelled.
func (r *round) judge() {
	r.turn = turnJudge
	r.deadline = r.env.Now().Add(JudgeTime)
	clear(r.ready)
	for c := range r.judged {
		var fit []*entry
		var keys []string
		for _, p := range r.players {
			text := r.answers[p.ID][c]
			if text == "" {
				continue
			}
			e := &entry{player: p, text: text, status: statusOK, challenges: map[string]bool{}}
			r.judged[c] = append(r.judged[c], e)
			if startsWith(text, r.letter) {
				fit, keys = append(fit, e), append(keys, matchKey(text))
			} else {
				e.status = statusLetter
			}
		}
		for i := range fit {
			for j := range i {
				if same(keys[i], keys[j]) {
					fit[i].status, fit[j].status = statusMatch, statusMatch
				}
			}
		}
	}
}

// tally counts the connected players who challenge e, and how many it takes to
// remove it: more than half of the connected players who did not write it.
func (r *round) tally(e *entry) (votes, needed int) {
	others := 0
	for _, id := range r.connected {
		if id == e.player.ID {
			continue
		}
		others++
		if e.challenges[id] {
			votes++
		}
	}
	return votes, others/2 + 1
}

// result ends judging and scores what survived.
func (r *round) result() {
	r.turn = turnResult
	r.deadline = r.env.Now().Add(ResultTime)
	for _, list := range r.judged {
		for _, e := range list {
			if e.status != statusOK {
				continue
			}
			if votes, needed := r.tally(e); votes >= needed {
				e.status = statusChallenged
			} else {
				r.scores[e.player.ID] += AnswerScore
			}
		}
	}
}

// Advance implements rooms.Advancer.
func (r *round) Advance(connected []string) bool {
	// Who is connected decides how many challenges it takes, so a change in it
	// is news while judging.
	changed := r.turn == turnJudge && !slices.Equal(r.connected, connected)
	r.connected = slices.Clone(connected)
	over := !r.env.Now().Before(r.deadline)
	everyone := !slices.ContainsFunc(connected, func(id string) bool { return !r.ready[id] })
	switch {
	case r.turn == turnWrite && (over || everyone):
		r.judge()
	case r.turn == turnJudge && (over || everyone):
		r.result()
	case r.turn == turnResult && over:
		r.turn = turnOver
	default:
		return changed
	}
	return true
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.turn == turnOver }

type answerView struct {
	Player     string `json:"player"`
	Name       string `json:"name"`
	Text       string `json:"text"`
	Status     string `json:"status"`
	Challenges int    `json:"challenges"`
	Needed     int    `json:"needed"`
	Challenged bool   `json:"challenged"` // by you
}

type view struct {
	Turn        int            `json:"turn"`
	Phase       string         `json:"phase"`
	Letter      string         `json:"letter"`
	Categories  []string       `json:"categories"`
	SecondsLeft int            `json:"secondsLeft"`
	Ready       int            `json:"ready"`
	Players     int            `json:"players"`
	YouReady    bool           `json:"youReady"`
	YourAnswers []string       `json:"yourAnswers,omitempty"`
	Answers     [][]answerView `json:"answers,omitempty"` // by category, from judging on
}

// View implements rooms.Round. While writing, a player's answers are in their
// own view only.
func (r *round) View(id string) any {
	v := view{
		Turn: min(r.turn, turnResult), Phase: phases[r.turn], Letter: r.letter, Categories: r.categories,
		SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline),
		Players:     len(r.players), YouReady: r.ready[id],
	}
	for _, ready := range r.ready {
		if ready {
			v.Ready++
		}
	}
	if s, ok := r.answers[id]; ok {
		v.YourAnswers = slices.Clone(s[:])
	}
	if r.turn == turnWrite {
		return v
	}
	for _, list := range r.judged {
		out := []answerView{}
		for _, e := range list {
			votes, needed := r.tally(e)
			out = append(out, answerView{
				Player: e.player.ID, Name: e.player.Name, Text: e.text, Status: e.status,
				Challenges: votes, Needed: needed, Challenged: e.challenges[id],
			})
		}
		v.Answers = append(v.Answers, out)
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
	var out []rooms.Highlight
	for _, p := range r.players {
		if r.scores[p.ID] == CategoriesPerRound*AnswerScore {
			out = append(out, rooms.Highlight{Label: "Clean sweep", PlayerID: p.ID})
		}
	}
	// The answer the most people had in common.
	best, text := 1, ""
	for _, list := range r.judged {
		for _, e := range list {
			if e.status != statusMatch {
				continue
			}
			n := 0
			for _, o := range list {
				if o.status == statusMatch && same(matchKey(e.text), matchKey(o.text)) {
					n++
				}
			}
			if n > best {
				best, text = n, e.text
			}
		}
	}
	if text != "" {
		out = append(out, rooms.Highlight{Label: "Great minds", Text: text})
	}
	return out
}
