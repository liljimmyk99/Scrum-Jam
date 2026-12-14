package race

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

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
	"guess-the-word/" + today:       `{"answer":"CRANE"}`,
	"guess-the-word/2026-12-01":     `{"answer":"SLATE"}`,
	"guess-the-word/2026-12-20":     `{"answer":"FUTUR"}`,
	"guess-the-equation/" + today:   `{"equation":"6*9-7=47"}`,
	"group-the-words/" + today:      `{"groups":[{"name":"Git commands","words":["PUSH","PULL","MERGE","FETCH"]},{"name":"Board games","words":["CHESS","RISK","CLUE","SORRY"]},{"name":"Agile words","words":["SPRINT","STANDUP","RETRO","DEMO"]},{"name":"___ board","words":["KEY","SURF","SKATE","CARD"]}]}`,
	"guess-the-equation/2026-12-02": `{"equation":"oops"}`,
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

var players = []rooms.Player{{ID: "a", Name: "Ann"}, {ID: "b", Name: "Bob"}, {ID: "c", Name: "Cy"}}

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

func move(r *round, id string, action any) error {
	a, _ := json.Marshal(action)
	m, _ := json.Marshal(map[string]json.RawMessage{"action": a})
	return r.Move(id, m)
}

func viewJSON(t *testing.T, r *round, id string) string {
	t.Helper()
	b, err := json.Marshal(r.View(id))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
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
		{`{"game":"guess-the-word","date":"2026-12-01","minutes":3}`, nil},
		{`{"game":"group-the-words","minutes":10}`, nil},
		{`{"game":"word-hunt"}`, ErrInvalidOptions},
		{`{"game":"../etc"}`, ErrInvalidOptions},
		{`{"minutes":4}`, ErrInvalidOptions},
		{`{"date":"2026-13-01"}`, ErrInvalidOptions},
		{`{"date":"../../x"}`, ErrInvalidOptions},
		{`{"extra":1}`, ErrInvalidOptions},
		{`[]`, ErrInvalidOptions},
		{`{"date":"2026-12-20"}`, ErrNoPuzzle}, // exists, but in the future
		{`{"date":"2026-11-01"}`, ErrNoPuzzle},
		{`{"game":"guess-the-equation","date":"2026-12-02"}`, nil}, // checked below
	} {
		var raw json.RawMessage
		if tc.options != "" {
			raw = json.RawMessage(tc.options)
		}
		_, err := g.NewConfiguredRound(players, env, raw)
		if tc.options == `{"game":"guess-the-equation","date":"2026-12-02"}` {
			if err == nil {
				t.Errorf("a bad puzzle file started a race")
			}
			continue
		}
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.options, err, tc.want)
		}
	}
	info := g.Info()
	if info.Slug != Slug || info.Setup == nil || len(info.Setup.(setup).Games) != 3 {
		t.Errorf("info = %+v", info)
	}
}

func TestGuessTheWordRace(t *testing.T) {
	r, c := start(t, `{"game":"guess-the-word","minutes":5}`)
	for _, tc := range []struct {
		action any
		want   rooms.Error
	}{
		{"CRAN", "invalid_guess"},
		{"ZZZZZ", "not_in_word_list"},
		{5, rooms.ErrInvalidMove},
	} {
		if err := move(r, "a", tc.action); !errors.Is(err, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.action, err, tc.want)
		}
	}
	if err := r.Move("a", json.RawMessage(`{"action":"CRANE","x":1}`)); !errors.Is(err, rooms.ErrInvalidMove) {
		t.Errorf("unknown field: %v", err)
	}
	if n := len(r.racers["a"].actions); n != 0 {
		t.Fatalf("refused moves were kept: %d", n)
	}

	c.t = c.t.Add(30 * time.Second)
	if err := move(r, "a", "slate"); err != nil {
		t.Fatal(err)
	}
	if err := move(r, "a", "CRANE"); err != nil {
		t.Fatal(err)
	}
	if err := move(r, "a", "CRANE"); !errors.Is(err, rooms.Error("already_finished")) {
		t.Errorf("after finishing: %v", err)
	}
	a := viewJSON(t, r, "a")
	if !strings.Contains(a, `"answer":["CRANE"]`) || !strings.Contains(a, `"actions":["SLATE","CRANE"]`) {
		t.Errorf("the winner's view: %s", a)
	}
	for _, id := range []string{"b", "watcher"} {
		if v := viewJSON(t, r, id); strings.Contains(v, "CRANE") || strings.Contains(v, "SLATE") {
			t.Errorf("%s sees another player's board or the answer: %s", id, v)
		}
	}
	if strings.Contains(viewJSON(t, r, "watcher"), `"you"`) {
		t.Error("a watcher has a board")
	}
	v := r.View("b").(view)
	if v.Standings[0].ID != "a" || v.Standings[0].Status != Solved || v.Standings[0].Moves != 2 || v.Standings[0].Ms != 30000 {
		t.Errorf("standings = %+v", v.Standings)
	}

	// b runs out of tries; c is away, so the race ends once b is done.
	for _, g := range []string{"SLATE", "ABOUT", "OTHER", "WHICH", "THEIR", "THERE"} {
		if err := move(r, "b", g); err != nil {
			t.Fatalf("%s: %v", g, err)
		}
	}
	if r.racers["b"].status != Failed || !strings.Contains(viewJSON(t, r, "b"), "CRANE") {
		t.Errorf("b: %s", viewJSON(t, r, "b"))
	}
	if r.Advance([]string{"a", "b", "c"}) {
		t.Error("ended while c is racing")
	}
	if !r.Advance([]string{"a", "b"}) || !r.over || r.Done(nil) {
		t.Fatal("did not reveal once everyone connected finished")
	}
	if v := viewJSON(t, r, "c"); !strings.Contains(v, `"answer":["CRANE"]`) {
		t.Errorf("no answer at the reveal: %s", v)
	}
	if err := move(r, "c", "CRANE"); !errors.Is(err, rooms.Error("too_late")) {
		t.Errorf("move at the reveal: %v", err)
	}
	c.t = c.t.Add(RevealTime)
	if !r.Advance([]string{"a"}) || !r.Done(nil) {
		t.Fatal("not done after the reveal")
	}
	scores := map[string]int{}
	for _, s := range r.Scores() {
		scores[s.PlayerID] = s.Points
	}
	if scores["a"] != SolvedScore+45 || scores["b"] != 0 || scores["c"] != 0 {
		t.Errorf("scores = %v", scores)
	}
	h := r.Highlights()
	if len(h) != 2 || h[0].PlayerID != "a" || h[0].Text != "0:30.0" || h[1].Text != "CRANE" {
		t.Errorf("highlights = %+v", h)
	}
}

func TestTimeLimit(t *testing.T) {
	r, c := start(t, `{"minutes":3}`)
	c.t = c.t.Add(3*time.Minute - time.Millisecond)
	if r.Advance([]string{"a"}) {
		t.Fatal("ended early")
	}
	if v := r.View("a").(view); v.SecondsLeft != 1 || v.Limit != 180 || v.Answer != nil {
		t.Errorf("view = %+v", v)
	}
	c.t = c.t.Add(time.Millisecond)
	if err := move(r, "a", "CRANE"); !errors.Is(err, rooms.Error("too_late")) {
		t.Errorf("move after time: %v", err)
	}
	if !r.Advance([]string{"a"}) || !r.over {
		t.Fatal("did not end on time")
	}
}

func TestReplayGames(t *testing.T) {
	r, _ := start(t, `{"game":"guess-the-equation"}`)
	if err := move(r, "a", "1+1+1=99"); !errors.Is(err, rooms.Error("not_equation")) {
		t.Errorf("not an equation: %v", err)
	}
	if err := move(r, "a", "2*3+4=10"); err != nil {
		t.Fatal(err)
	}
	if err := move(r, "a", "2*3+4=10"); !errors.Is(err, rooms.Error("already_guessed")) {
		t.Errorf("repeat: %v", err)
	}
	if v := viewJSON(t, r, "a"); strings.Contains(v, "6*9") || strings.Contains(v, "6×9") {
		t.Errorf("answer before the end: %s", v)
	}
	if err := move(r, "a", "6*9-7=47"); err != nil {
		t.Fatal(err)
	}
	if r.racers["a"].status != Solved || !strings.Contains(viewJSON(t, r, "a"), "6×9-7=47") {
		t.Errorf("view = %s", viewJSON(t, r, "a"))
	}

	g, _ := start(t, `{"game":"group-the-words"}`)
	if err := move(g, "a", []string{"PUSH", "PULL", "MERGE", "CHESS"}); err != nil {
		t.Fatal(err)
	}
	if v := viewJSON(t, g, "a"); !strings.Contains(v, `"oneAway":true`) || strings.Contains(v, "Git commands") {
		t.Errorf("view = %s", v)
	}
	if err := move(g, "a", []string{"PUSH", "NOPE", "MERGE", "FETCH"}); !errors.Is(err, rooms.Error("invalid_guess")) {
		t.Errorf("unknown word: %v", err)
	}
	for _, group := range [][]string{
		{"PUSH", "PULL", "MERGE", "FETCH"}, {"CHESS", "RISK", "CLUE", "SORRY"},
		{"SPRINT", "STANDUP", "RETRO", "DEMO"}, {"KEY", "SURF", "SKATE", "CARD"},
	} {
		if err := move(g, "a", group); err != nil {
			t.Fatal(err)
		}
	}
	if g.racers["a"].status != Solved || g.racers["a"].reply == nil {
		t.Errorf("not solved: %+v", g.racers["a"])
	}
	if ans := g.View("a").(view).Answer; len(ans) != 4 || ans[0] != "Git commands: PUSH, PULL, MERGE, FETCH" {
		t.Errorf("answer = %v", ans)
	}
}
