package vote

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/daily"
	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

const today = "2026-12-13"

type files map[string]string // game/date -> JSON

func (f files) ForDate(game, date string) (json.RawMessage, error) {
	raw, ok := f[game+"/"+date]
	if !ok {
		return nil, puzzles.ErrNotFound
	}
	return json.RawMessage(raw), nil
}

var testFiles = files{
	"guess-the-word/" + today:     `{"answer":"CRANE"}`,
	"guess-the-word/2026-12-01":   `{"answer":"SLATE"}`,
	"guess-the-word/2026-12-20":   `{"answer":"FUTUR"}`,
	"guess-the-equation/" + today: `{"equation":"6*9-7=47"}`,
	"group-the-words/" + today:    `{"groups":[{"name":"Git commands","words":["PUSH","PULL","MERGE","FETCH"]},{"name":"Board games","words":["CHESS","RISK","CLUE","SORRY"]},{"name":"Agile words","words":["SPRINT","STANDUP","RETRO","DEMO"]},{"name":"___ board","words":["KEY","SURF","SKATE","CARD"]}]}`,
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

var players = []rooms.Player{{ID: "a", Name: "Ann"}, {ID: "b", Name: "Bob"}, {ID: "c", Name: "Cy"}, {ID: "d", Name: "Di"}}

var everyone = []string{"a", "b", "c", "d"}

func start(t *testing.T, options string) (*round, *clock) {
	t.Helper()
	c := &clock{time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)}
	var raw json.RawMessage
	if options != "" {
		raw = json.RawMessage(options)
	}
	r, err := New(testFiles, func() string { return today }).
		NewConfiguredRound(players, rooms.Env{Now: c.now, Rand: rand.New(rand.NewPCG(1, 2))}, raw)
	if err != nil {
		t.Fatal(err)
	}
	return r.(*round), c
}

func vote(r *round, id string, action any) error {
	a, _ := json.Marshal(action)
	m, _ := json.Marshal(map[string]any{"turn": r.turn, "action": json.RawMessage(a)})
	return r.Move(id, m)
}

func mustVote(t *testing.T, r *round, votes map[string]any) {
	t.Helper()
	for _, id := range everyone {
		if action, ok := votes[id]; ok {
			if err := vote(r, id, action); err != nil {
				t.Fatalf("%s votes %v: %v", id, action, err)
			}
		}
	}
}

func viewJSON(t *testing.T, r *round, id string) string {
	t.Helper()
	b, err := json.Marshal(r.View(id))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func played(r *round) []string {
	var out []string
	for _, h := range r.history {
		out = append(out, ActionText(h))
	}
	return out
}

func TestOptions(t *testing.T) {
	g := New(testFiles, func() string { return today })
	env := rooms.Env{Now: time.Now, Rand: rand.New(rand.NewPCG(1, 2))}
	for _, tc := range []struct {
		options string
		want    error
	}{
		{``, nil},
		{`{}`, nil},
		{`{"game":"guess-the-word","date":"2026-12-01","seconds":20}`, nil},
		{`{"game":"group-the-words","seconds":60}`, nil},
		{`{"game":"word-hunt"}`, daily.ErrInvalidOptions},
		{`{"game":"../etc"}`, daily.ErrInvalidOptions},
		{`{"seconds":25}`, daily.ErrInvalidOptions},
		{`{"minutes":5}`, daily.ErrInvalidOptions},
		{`{"date":"../../x"}`, daily.ErrInvalidOptions},
		{`{"date":"2026-12-20"}`, daily.ErrNoPuzzle}, // exists, but in the future
		{`{"date":"2026-11-01"}`, daily.ErrNoPuzzle},
	} {
		var raw json.RawMessage
		if tc.options != "" {
			raw = json.RawMessage(tc.options)
		}
		if _, err := g.NewConfiguredRound(players, env, raw); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.options, err, tc.want)
		}
	}
	info := g.Info()
	if info.Slug != Slug || len(info.Setup.(setup).Games) != 3 {
		t.Errorf("info = %+v", info)
	}
}

// Only legal guesses count, checked against the shared board.
func TestVotesAreChecked(t *testing.T) {
	r, _ := start(t, `{"game":"guess-the-word"}`)
	for _, tc := range []struct {
		action any
		want   rooms.Error
	}{
		{"CRAN", "invalid_guess"},
		{"ZZZZZ", "not_in_word_list"},
		{5, rooms.ErrInvalidMove},
	} {
		if err := vote(r, "a", tc.action); !errors.Is(err, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.action, err, tc.want)
		}
	}
	for _, m := range []string{`{"turn":1,"action":"CRANE","x":1}`, `{"turn":1}`, `[]`} {
		if err := r.Move("a", json.RawMessage(m)); !errors.Is(err, rooms.ErrInvalidMove) {
			t.Errorf("%s: %v", m, err)
		}
	}
	if err := r.Move("a", json.RawMessage(`{"turn":2,"action":"CRANE"}`)); !errors.Is(err, rooms.Error("wrong_turn")) {
		t.Errorf("wrong turn: %v", err)
	}
	if len(r.ballots) != 0 {
		t.Fatalf("refused votes were kept: %v", r.ballots)
	}
}

func TestTallyTieBreakAndDisconnects(t *testing.T) {
	r, c := start(t, `{"game":"guess-the-word","seconds":30}`)
	// b suggests SLATE first; a and c vote ABOUT, d SLATE: a 2-2 tie that
	// SLATE wins, as b's vote for it came first.
	mustVote(t, r, map[string]any{"b": "slate"})
	mustVote(t, r, map[string]any{"a": "ABOUT", "c": "about"})
	if err := vote(r, "b", "SLATE"); err != nil { // the same vote again keeps its place
		t.Fatal(err)
	}

	// While the turn is open: counts and who has voted, but not who voted what.
	v := r.View("watcher").(view)
	if len(v.Tally) != 2 || ActionText(v.Tally[0].Action) != "ABOUT" || v.Tally[0].Count != 2 || v.Tally[1].Count != 1 {
		t.Errorf("tally = %+v", v.Tally)
	}
	if strings.Join(v.Voted, ",") != "a,b,c" || v.You != nil {
		t.Errorf("voted = %v, you = %v", v.Voted, v.You)
	}
	if js := viewJSON(t, r, "a"); strings.Contains(js, "voters") || !strings.Contains(js, `"you":{"vote":"ABOUT"}`) {
		t.Errorf("a's view: %s", js)
	}
	if r.Advance(everyone) {
		t.Fatal("closed before d voted")
	}
	mustVote(t, r, map[string]any{"d": "SLATE"})
	c.t = c.t.Add(5 * time.Second)
	if !r.Advance(everyone) {
		t.Fatal("did not close once everyone voted")
	}
	if got := played(r); len(got) != 1 || got[0] != "SLATE" {
		t.Fatalf("played %v", got)
	}
	last := r.View("a").(view).Last
	if last == nil || !last.Tie || last.By != "b" || last.Turn != 1 || len(last.Options) != 2 ||
		strings.Join(last.Options[0].Voters, ",") != "b,d" || strings.Join(last.Options[1].Voters, ",") != "a,c" {
		t.Errorf("last = %+v", last)
	}
	if r.turn != 2 || len(r.ballots) != 0 || r.View("a").(view).SecondsLeft != 30 {
		t.Errorf("turn 2 did not start fresh: %d %v", r.turn, r.ballots)
	}

	// The answer is nowhere before the end.
	for _, id := range []string{"a", "watcher"} {
		if js := viewJSON(t, r, id); strings.Contains(js, "CRANE") || strings.Contains(js, `"answer"`) {
			t.Errorf("%s sees the answer: %s", id, js)
		}
	}

	// Turn 2: c and d drop out mid-turn; the turn closes once a and b, the
	// connected ones, have voted.
	if err := r.Move("a", json.RawMessage(`{"turn":1,"action":"CRANE"}`)); !errors.Is(err, rooms.Error("wrong_turn")) {
		t.Errorf("a vote for the closed turn: %v", err)
	}
	mustVote(t, r, map[string]any{"a": "CRANE", "b": "CRANE"})
	if r.Advance(everyone) {
		t.Fatal("closed while c and d are connected and have not voted")
	}
	if !r.Advance([]string{"a", "b"}) || !r.over || r.status != daily.Solved {
		t.Fatalf("did not solve: over=%v status=%v", r.over, r.status)
	}
	if err := vote(r, "c", "CRANE"); !errors.Is(err, rooms.Error("too_late")) {
		t.Errorf("vote at the reveal: %v", err)
	}
	if js := viewJSON(t, r, "watcher"); !strings.Contains(js, `"answer":["CRANE"]`) {
		t.Errorf("no answer at the reveal: %s", js)
	}
	if r.Advance([]string{"a"}) || r.Done(nil) {
		t.Fatal("the reveal ended early")
	}
	c.t = c.t.Add(RevealTime)
	if !r.Advance([]string{"a"}) || !r.Done(nil) {
		t.Fatal("not done after the reveal")
	}

	scores := map[string]int{}
	for _, s := range r.Scores() {
		scores[s.PlayerID] = s.Points
	}
	if scores["a"] != 60 || scores["b"] != 70 || scores["c"] != 50 || scores["d"] != 60 {
		t.Errorf("scores = %v", scores)
	}
	h := r.Highlights()
	if len(h) != 4 || h[0].Text != "2 guesses" || h[1].Label != "Winning guess" || h[1].PlayerID != "a" ||
		h[2].PlayerID != "b" || h[2].Text != "2 of 2 turns" || h[3].Text != "CRANE" {
		t.Errorf("highlights = %+v", h)
	}
}

// A changed vote moves to the back of the queue for the tie-break.
func TestChangedVote(t *testing.T) {
	r, _ := start(t, `{"game":"guess-the-word"}`)
	mustVote(t, r, map[string]any{"a": "SLATE", "b": "ABOUT"})
	mustVote(t, r, map[string]any{"a": "OTHER", "c": "SLATE"}) // SLATE's first vote is now c's
	mustVote(t, r, map[string]any{"d": "ABOUT"})
	got := r.tally()
	if len(got) != 3 || ActionText(got[0].Action) != "ABOUT" || got[0].Count != 2 ||
		ActionText(got[1].Action) != "OTHER" || got[2].by != "c" {
		t.Errorf("tally = %+v", got)
	}
}

func TestTurnTimer(t *testing.T) {
	r, c := start(t, `{"game":"guess-the-word","seconds":20}`)
	mustVote(t, r, map[string]any{"c": "SLATE"})
	c.t = c.t.Add(20*time.Second - time.Millisecond)
	if r.Advance(everyone) {
		t.Fatal("closed early")
	}
	c.t = c.t.Add(time.Millisecond)
	if err := vote(r, "a", "ABOUT"); !errors.Is(err, rooms.Error("too_late")) {
		t.Errorf("vote after time: %v", err)
	}
	if !r.Advance(everyone) || len(r.history) != 1 || r.turn != 2 {
		t.Fatalf("one vote was not played on time: %v", played(r))
	}
	if err := vote(r, "a", "SLATE"); !errors.Is(err, rooms.Error("already_guessed")) {
		t.Errorf("a guess already played: %v", err)
	}

	// Three turns with no vote at all end the game.
	for i := range MaxIdleTurns {
		if r.over {
			t.Fatalf("over after %d empty turns", i)
		}
		c.t = c.t.Add(20 * time.Second)
		if !r.Advance(everyone) {
			t.Fatal("an empty turn did not close")
		}
	}
	if !r.over || !r.stalled || r.status != daily.Failed || len(r.history) != 1 {
		t.Errorf("over=%v stalled=%v status=%v", r.over, r.stalled, r.status)
	}
	if h := r.Highlights(); h[0].Text != "Nobody voted for three turns" {
		t.Errorf("highlights = %+v", h)
	}
}

// Group the Words: the same four words in any order are one vote.
func TestGroupsVote(t *testing.T) {
	r, _ := start(t, `{"game":"group-the-words"}`)
	mustVote(t, r, map[string]any{
		"a": []string{"PUSH", "PULL", "MERGE", "FETCH"},
		"b": []string{"FETCH", "MERGE", "PULL", "PUSH"},
		"c": []string{"CHESS", "RISK", "CLUE", "SORRY"},
	})
	if err := vote(r, "d", []string{"PUSH", "NOPE", "MERGE", "FETCH"}); !errors.Is(err, rooms.Error("invalid_guess")) {
		t.Errorf("unknown word: %v", err)
	}
	if got := r.tally(); len(got) != 2 || got[0].Count != 2 {
		t.Fatalf("tally = %+v", got)
	}
	if !r.Advance([]string{"a", "b", "c"}) {
		t.Fatal("did not close")
	}
	js := viewJSON(t, r, "d")
	if !strings.Contains(js, "Git commands") || strings.Contains(js, "Board games") || strings.Contains(js, `"answer"`) {
		t.Errorf("view = %s", js)
	}
	// A set already found is no longer a legal vote.
	if err := vote(r, "a", []string{"PUSH", "PULL", "MERGE", "FETCH"}); !errors.Is(err, rooms.Error("invalid_guess")) {
		t.Errorf("found set: %v", err)
	}
}

func TestEquationVote(t *testing.T) {
	r, _ := start(t, `{"game":"guess-the-equation"}`)
	if err := vote(r, "a", "1+1+1=99"); !errors.Is(err, rooms.Error("not_equation")) {
		t.Errorf("not an equation: %v", err)
	}
	mustVote(t, r, map[string]any{"a": "6*9-7=47", "b": "6*9-7=47", "c": "2*3+4=10"})
	if !r.Advance([]string{"a", "b", "c"}) || r.status != daily.Solved || !r.over {
		t.Fatal("not solved")
	}
	if h := r.Highlights(); h[1].Text != "6×9-7=47" {
		t.Errorf("highlights = %+v", h)
	}
}
