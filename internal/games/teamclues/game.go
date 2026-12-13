// Package teamclues is the Team Clues room game: two teams race to find their
// words on a shared 5x5 grid from one-word clues. Only the clue-givers see the
// key.
package teamclues

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

func init() { rooms.Register(Game{}) }

// The shape of a round.
const (
	MinPlayers = 4

	GridSize     = 25
	StartWords   = 9
	SecondWords  = 8
	ClueTime     = 90 * time.Second
	GuessTime    = 120 * time.Second
	EndTime      = 10 * time.Second
	MaxTurns     = 20
	MaxClue      = 24
	MaxCount     = 9
	MaxSuggested = 3 // words one player may have suggested at a time

	WinScore  = 100
	WordScore = 10
)

// The colors of the grid. The first two are also the teams.
const (
	blue    = 0
	orange  = 1
	neutral = 2
	nobody  = -1
)

var colorNames = [...]string{"blue", "orange", "neutral"}

// The phases of a round.
const (
	phaseClue  = "clue"
	phaseGuess = "guess"
	phaseOver  = "over" // the full key, before Done
)

// Game implements rooms.Game.
type Game struct{}

// Info implements rooms.Game.
func (Game) Info() rooms.Info {
	return rooms.Info{
		Slug:  "team-clues",
		Title: "Team Clues",
		Blurb: "Two teams, one word grid. Find your words from one-word clues.",
		HowTo: []string{
			"Blue and Orange each have a clue-giver, who sees the key, and a picker, who guesses.",
			"The clue-giver sends one word and a number. The picker may guess one more than that.",
			"Everyone else suggests words. A wrong color ends the turn. First team to find all its words wins.",
		},
		MinPlayers: MinPlayers,
	}
}

// NewRound implements rooms.Game. Teams fill alternately in join order; the
// first of each gives the clues and the second picks.
func (Game) NewRound(players []rooms.Player, env rooms.Env) (rooms.Round, error) {
	if len(players) < MinPlayers {
		return nil, rooms.ErrNotEnoughPlayers
	}
	r := &round{players: players, env: env, sawKey: map[string]bool{}, suggested: map[string][]int{}}
	for i, p := range players {
		r.teams[i%2].members = append(r.teams[i%2].members, p.ID)
	}
	for t := range r.teams {
		tm := &r.teams[t]
		tm.giver, tm.picker = tm.members[0], tm.members[1]
		r.sawKey[tm.giver] = true
	}
	r.starting = env.Rand.IntN(2)
	r.team = r.starting

	colors := make([]int, 0, GridSize)
	for range StartWords {
		colors = append(colors, r.starting)
	}
	for range SecondWords {
		colors = append(colors, 1-r.starting)
	}
	for len(colors) < GridSize {
		colors = append(colors, neutral)
	}
	env.Rand.Shuffle(len(colors), func(i, j int) { colors[i], colors[j] = colors[j], colors[i] })
	for i, w := range env.Rand.Perm(len(words))[:GridSize] {
		r.tiles[i] = tile{word: words[w], color: colors[i]}
	}
	r.turn = 1
	r.openTurn()
	return r, nil
}

type tile struct {
	word     string
	color    int
	revealed bool
}

type team struct {
	members []string // in join order
	giver   string
	picker  string
	found   int // own words its picker revealed
}

type clue struct {
	word  string
	count int
	by    string // the name, kept in case the role moves on
}

// event is what last happened, for everyone to read.
type event struct {
	team   int
	reason string // "hit", "miss", "used", "ended", "time" or "noclue"
	tile   int    // of a hit, miss or used; else -1
}

type round struct {
	players []rooms.Player
	env     rooms.Env
	tiles   [GridSize]tile
	teams   [2]team
	sawKey  map[string]bool // everyone who has been a clue-giver

	starting  int
	team      int // whose turn it is
	turn      int // from 1
	phase     string
	deadline  time.Time
	clue      clue
	guesses   int              // words revealed this turn
	suggested map[string][]int // tile indexes by player, of the current turn
	last      *event
	winner    int
	done      bool
}

// openTurn starts the current team's turn.
func (r *round) openTurn() {
	r.phase, r.clue, r.guesses = phaseClue, clue{}, 0
	clear(r.suggested)
	r.deadline = r.env.Now().Add(ClueTime)
}

// left is how many of a team's words are still hidden.
func (r *round) left(t int) (n int) {
	for _, tl := range r.tiles {
		if tl.color == t && !tl.revealed {
			n++
		}
	}
	return n
}

// finish shows the key for a while before the round is done.
func (r *round) finish(winner int) {
	r.phase, r.winner = phaseOver, winner
	clear(r.suggested)
	r.deadline = r.env.Now().Add(EndTime)
}

// endTurn hands over to the other team, or ends the game at the turn cap.
func (r *round) endTurn() {
	if r.turn >= MaxTurns {
		switch b, o := r.left(blue), r.left(orange); {
		case b < o:
			r.finish(blue)
		case o < b:
			r.finish(orange)
		default:
			r.finish(nobody)
		}
		return
	}
	r.turn++
	r.team = 1 - r.team
	r.openTurn()
}

// teamOf is the team a player is on, or nobody for a watcher.
func (r *round) teamOf(id string) int {
	for t := range r.teams {
		if slices.Contains(r.teams[t].members, id) {
			return t
		}
	}
	return nobody
}

func (r *round) name(id string) string {
	for _, p := range r.players {
		if p.ID == id {
			return p.Name
		}
	}
	return ""
}

// canSuggest reports whether id helps the team on turn: not a role holder, and
// never someone who has seen the key.
func (r *round) canSuggest(id string) bool {
	tm := &r.teams[r.team]
	return r.teamOf(id) == r.team && id != tm.picker && !r.sawKey[id]
}

// handOver passes the roles of the team on turn to connected teammates if
// their holders are away. With nobody eligible the role stays where it is and
// the timer takes the turn.
func (r *round) handOver(connected []string) (changed bool) {
	tm := &r.teams[r.team]
	here := func(id string) bool { return slices.Contains(connected, id) }
	// pick is the first connected member who passes ok.
	pick := func(ok func(string) bool) (string, bool) {
		for _, id := range tm.members {
			if here(id) && ok(id) {
				return id, true
			}
		}
		return "", false
	}
	if !here(tm.giver) {
		// A former clue-giver first, as they have seen the key already. Never
		// the picker: that would leave nobody able to pick.
		id, ok := pick(func(id string) bool { return r.sawKey[id] })
		if !ok {
			id, ok = pick(func(id string) bool { return id != tm.picker })
		}
		if ok {
			tm.giver, r.sawKey[id], changed = id, true, true
			delete(r.suggested, id)
		}
	}
	if !here(tm.picker) {
		if id, ok := pick(func(id string) bool { return !r.sawKey[id] }); ok {
			tm.picker, changed = id, true
			delete(r.suggested, id)
		}
	}
	return changed
}

type move struct {
	Turn    int     `json:"turn"`
	Clue    *string `json:"clue"`
	Count   int     `json:"count"`
	Guess   *int    `json:"guess"`
	Suggest *int    `json:"suggest"`
	End     bool    `json:"end"`
}

// Move takes one of {"turn":n,"clue":word,"count":1-9} (clue-giver),
// {"turn":n,"guess":tile} or {"turn":n,"end":true} (picker) and
// {"turn":n,"suggest":tile} (the rest of the team; again to take it back).
// Tiles are numbered from 0.
func (r *round) Move(id string, raw json.RawMessage) error {
	var m move
	if err := rooms.DecodeStrict(raw, &m); err != nil {
		return rooms.ErrInvalidMove
	}
	actions := 0
	for _, set := range []bool{m.Clue != nil, m.Guess != nil, m.Suggest != nil, m.End} {
		if set {
			actions++
		}
	}
	if actions != 1 || (m.Clue == nil && m.Count != 0) {
		return rooms.ErrInvalidMove
	}
	want := phaseGuess
	if m.Clue != nil {
		want = phaseClue
	}
	if m.Turn != r.turn || r.phase != want {
		return rooms.Error("too_late")
	}
	tm := &r.teams[r.team]
	switch {
	case m.Clue != nil:
		if id != tm.giver {
			return rooms.Error("not_your_role")
		}
		return r.giveClue(id, *m.Clue, m.Count)
	case m.Suggest != nil:
		if !r.canSuggest(id) {
			return rooms.Error("not_your_role")
		}
		return r.suggest(id, *m.Suggest)
	}
	if id != tm.picker {
		return rooms.Error("not_your_role")
	}
	if m.End {
		r.last = &event{r.team, "ended", -1}
		r.endTurn()
		return nil
	}
	return r.guess(*m.Guess)
}

func (r *round) giveClue(id, text string, count int) error {
	word, err := rooms.CleanText(text, MaxClue)
	if err != nil || strings.ContainsFunc(word, unicode.IsSpace) || count < 1 || count > MaxCount {
		return rooms.Error("bad_clue")
	}
	for _, tl := range r.tiles {
		if strings.EqualFold(tl.word, word) {
			return rooms.Error("clue_on_grid")
		}
	}
	r.clue = clue{strings.ToUpper(word), count, r.name(id)}
	r.phase, r.last = phaseGuess, nil
	r.deadline = r.env.Now().Add(GuessTime)
	return nil
}

// hidden checks that i names a tile still in play.
func (r *round) hidden(i int) error {
	if i < 0 || i >= GridSize {
		return rooms.ErrInvalidMove
	}
	if r.tiles[i].revealed {
		return rooms.Error("already_revealed")
	}
	return nil
}

func (r *round) suggest(id string, i int) error {
	if err := r.hidden(i); err != nil {
		return err
	}
	mine := r.suggested[id]
	if at := slices.Index(mine, i); at >= 0 {
		mine = slices.Delete(mine, at, at+1)
	} else {
		mine = append(mine, i)
		if len(mine) > MaxSuggested {
			mine = slices.Delete(mine, 0, 1) // the oldest makes room
		}
	}
	r.suggested[id] = mine
	return nil
}

func (r *round) guess(i int) error {
	if err := r.hidden(i); err != nil {
		return err
	}
	color := r.tiles[i].color
	r.tiles[i].revealed = true
	for id, mine := range r.suggested {
		r.suggested[id] = slices.DeleteFunc(mine, func(at int) bool { return at == i })
	}
	if color == r.team {
		r.teams[r.team].found++
		r.guesses++
	}
	// Either team wins the moment its last word is shown, whoever showed it.
	if color != neutral && r.left(color) == 0 {
		r.last = &event{r.team, "hit", i}
		if color != r.team {
			r.last.reason = "miss"
		}
		r.finish(color)
		return nil
	}
	switch {
	case color != r.team:
		r.last = &event{r.team, "miss", i}
		r.endTurn()
	case r.guesses > r.clue.count:
		r.last = &event{r.team, "used", i}
		r.endTurn()
	default:
		r.last = &event{r.team, "hit", i}
	}
	return nil
}

// Advance implements rooms.Advancer.
func (r *round) Advance(connected []string) bool {
	if r.done {
		return false
	}
	over := !r.env.Now().Before(r.deadline)
	if r.phase == phaseOver {
		r.done = over
		return over
	}
	changed := r.handOver(connected)
	if over {
		reason := "time"
		if r.phase == phaseClue {
			reason = "noclue"
		}
		r.last = &event{r.team, reason, -1}
		r.endTurn()
		if r.phase != phaseOver {
			r.handOver(connected)
		}
		changed = true
	}
	return changed
}

// Done implements rooms.Round.
func (r *round) Done([]string) bool { return r.done }

type person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type teamView struct {
	Team    string   `json:"team"`
	Left    int      `json:"left"`
	Giver   person   `json:"clueGiver"`
	Picker  person   `json:"picker"`
	Members []person `json:"members"`
}

type tileView struct {
	Word  string `json:"word"`
	Color string `json:"color,omitempty"` // once revealed
	// Key is the color of a hidden word, for clue-givers and after the end.
	Key         string   `json:"key,omitempty"`
	Suggestions []string `json:"suggestions,omitempty"` // names, own team only
	Mine        bool     `json:"mine,omitempty"`        // the viewer suggested it
}

type clueView struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
	By    string `json:"by"`
}

type eventView struct {
	Team   string `json:"team"`
	Reason string `json:"reason"`
	Word   string `json:"word,omitempty"`
	Color  string `json:"color,omitempty"`
}

type view struct {
	Turn        int         `json:"turn"`
	MaxTurns    int         `json:"maxTurns"`
	Phase       string      `json:"phase"`
	Team        string      `json:"team"` // whose turn
	SecondsLeft int         `json:"secondsLeft"`
	Teams       [2]teamView `json:"teams"` // blue, orange
	YourTeam    string      `json:"yourTeam,omitempty"`
	Role        string      `json:"role"` // "cluegiver", "picker", "suggester", "sidelined" or "watcher"
	Tiles       []tileView  `json:"tiles"`
	Clue        *clueView   `json:"clue,omitempty"`
	Guesses     int         `json:"guesses"` // words found this turn
	Last        *eventView  `json:"last,omitempty"`
	Winner      string      `json:"winner,omitempty"` // once over; empty for a tie
}

// View implements rooms.Round.
func (r *round) View(id string) any {
	yours := r.teamOf(id)
	over := r.phase == phaseOver
	v := view{
		Turn: r.turn, MaxTurns: MaxTurns, Phase: r.phase, Team: colorNames[r.team],
		SecondsLeft: rooms.SecondsLeft(r.env.Now(), r.deadline),
		Role:        "watcher", Guesses: r.guesses,
	}
	for t, tm := range r.teams {
		who := func(id string) person { return person{id, r.name(id)} }
		tv := teamView{Team: colorNames[t], Left: r.left(t), Giver: who(tm.giver), Picker: who(tm.picker)}
		for _, m := range tm.members {
			tv.Members = append(tv.Members, who(m))
		}
		v.Teams[t] = tv
	}
	key := false
	if yours != nobody {
		tm := r.teams[yours]
		v.YourTeam = colorNames[yours]
		switch {
		case id == tm.giver:
			v.Role, key = "cluegiver", true
		case id == tm.picker:
			v.Role = "picker"
		case r.sawKey[id]:
			v.Role = "sidelined"
		default:
			v.Role = "suggester"
		}
	}
	for i, tl := range r.tiles {
		tv := tileView{Word: tl.word}
		switch {
		case tl.revealed:
			tv.Color = colorNames[tl.color]
		case key || over:
			tv.Key = colorNames[tl.color]
		}
		if yours == r.team {
			for _, p := range r.players {
				if slices.Contains(r.suggested[p.ID], i) {
					tv.Suggestions = append(tv.Suggestions, p.Name)
					tv.Mine = tv.Mine || p.ID == id
				}
			}
		}
		v.Tiles = append(v.Tiles, tv)
	}
	if r.clue.word != "" {
		v.Clue = &clueView{r.clue.word, r.clue.count, r.clue.by}
	}
	if e := r.last; e != nil {
		v.Last = &eventView{Team: colorNames[e.team], Reason: e.reason}
		if e.tile >= 0 {
			v.Last.Word, v.Last.Color = r.tiles[e.tile].word, colorNames[r.tiles[e.tile].color]
		}
	}
	if over && r.winner != nobody {
		v.Winner = colorNames[r.winner]
	}
	return v
}

// Scores implements rooms.Round.
func (r *round) Scores() []rooms.Score {
	out := make([]rooms.Score, len(r.players))
	for i, p := range r.players {
		t := r.teamOf(p.ID)
		points := WordScore * r.teams[t].found
		if r.phase == phaseOver && r.winner == t {
			points += WinScore
		}
		out[i] = rooms.Score{PlayerID: p.ID, Points: points}
	}
	return out
}

// Highlights implements rooms.Round.
func (r *round) Highlights() []rooms.Highlight {
	if r.phase != phaseOver {
		return nil
	}
	text := "Nobody, it is a tie"
	switch r.winner {
	case blue:
		text = "Blue"
	case orange:
		text = "Orange"
	}
	return []rooms.Highlight{{Label: "Winning team", Text: text}}
}
