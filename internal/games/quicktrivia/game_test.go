package quicktrivia

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

var ids = []string{"p1", "p2", "p3"}

func newRound(t *testing.T) (*round, *time.Time) {
	t.Helper()
	now := time.Unix(1000, 0)
	env := rooms.Env{Now: func() time.Time { return now }, Rand: rand.New(rand.NewPCG(1, 2))}
	r, err := Game{}.NewRound([]rooms.Player{{ID: "p1", Name: "Ann"}, {ID: "p2", Name: "Bo"}, {ID: "p3", Name: "Cy"}}, env)
	if err != nil {
		t.Fatal(err)
	}
	return r.(*round), &now
}

func send(r *round, id string, number, option int) error {
	return r.Move(id, json.RawMessage(fmt.Sprintf(`{"question":%d,"answer":%d}`, number, option)))
}

func viewOf(r *round, id string) view { return r.View(id).(view) }

func keys(t *testing.T, r *round, id string) map[string]any {
	t.Helper()
	raw, err := json.Marshal(r.View(id))
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAnswerAndScoresStayHiddenUntilTheReveal(t *testing.T) {
	r, now := newRound(t)
	right := r.asked[0].correct
	if err := send(r, "p1", 1, right); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(AnswerTime / 2)
	if err := send(r, "p2", 1, right); err != nil {
		t.Fatal(err)
	}
	if r.Advance(ids) {
		t.Fatal("revealed with one still to answer")
	}
	for _, id := range []string{"p1", "p3", "watcher"} {
		m := keys(t, r, id)
		for _, k := range []string{"correct", "picks", "gained"} {
			if _, ok := m[k]; ok {
				t.Errorf("%s sees %s early", id, k)
			}
		}
		if id != "p1" && m["yourAnswer"] != nil {
			t.Errorf("%s sees an answer: %v", id, m["yourAnswer"])
		}
		for _, s := range viewOf(r, id).Standings {
			if s.Points != 0 {
				t.Errorf("points leak before the reveal: %+v", s)
			}
		}
	}
	if err := send(r, "p3", 1, (right+1)%4); err != nil {
		t.Fatal(err)
	}
	if !r.Advance(ids) {
		t.Fatal("not revealed")
	}
	v := viewOf(r, "p2")
	if !v.Revealed || *v.Correct != right || *v.Gained != 75 || v.Picks[right] != 2 {
		t.Errorf("reveal: %+v", v)
	}
	if w := viewOf(r, "watcher"); w.Gained != nil || w.YourAnswer != nil || w.Correct == nil {
		t.Errorf("watcher: %+v", w)
	}
	want := []rooms.Score{{PlayerID: "p1", Points: 100}, {PlayerID: "p2", Points: 75}, {PlayerID: "p3"}}
	if got := r.Scores(); !slices.Equal(got, want) {
		t.Errorf("scores %v", got)
	}
	h := r.Highlights()
	if len(h) != 1 || h[0].PlayerID != "p1" || h[0].Text != "0.0 s" {
		t.Errorf("highlights %+v", h)
	}
}

func TestBadMovesAreRefused(t *testing.T) {
	r, now := newRound(t)
	for _, bad := range []string{`{}`, `{"question":1}`, `{"question":1,"answer":4}`, `{"question":1,"answer":-1}`, `{"question":1,"answer":0,"x":1}`, `{"question":1,"answer":"0"}`, `nope`} {
		if err := r.Move("p1", json.RawMessage(bad)); err != rooms.ErrInvalidMove {
			t.Errorf("%s: %v", bad, err)
		}
	}
	if err := send(r, "p1", 2, 0); err != rooms.Error("too_late") {
		t.Errorf("another question: %v", err)
	}
	if len(r.answers) != 0 {
		t.Fatal("a refused move was kept")
	}
	if err := send(r, "p1", 1, 0); err != nil {
		t.Fatal(err)
	}
	if err := send(r, "p1", 1, 1); err != rooms.Error("already_answered") {
		t.Errorf("second answer: %v", err)
	}
	if r.answers["p1"].option != 0 {
		t.Error("answer changed")
	}
	*now = now.Add(AnswerTime)
	if err := send(r, "p2", 1, 0); err != rooms.Error("too_late") {
		t.Errorf("after the deadline: %v", err)
	}
	r.Advance(ids)
	if err := send(r, "p2", 1, 0); err != rooms.Error("too_late") {
		t.Errorf("during the reveal: %v", err)
	}
}

func TestTimersRunTheWholeRound(t *testing.T) {
	r, now := newRound(t)
	for i := range 2 * QuestionsPerRound {
		if r.Done(ids) {
			t.Fatalf("done after %d steps", i)
		}
		if r.Advance(ids) {
			t.Fatalf("advanced before the deadline at step %d", i)
		}
		if i%2 == 0 {
			*now = now.Add(AnswerTime)
		} else {
			*now = now.Add(RevealTime)
		}
		if !r.Advance(ids) {
			t.Fatalf("step %d did not advance", i)
		}
	}
	if !r.Done(ids) || r.Advance(ids) {
		t.Error("round not over")
	}
	if len(r.Scores()) != 3 || len(r.Highlights()) != 0 {
		t.Error("scores or highlights wrong with no answers")
	}
}

func TestWholeRoundWithADroppedPlayer(t *testing.T) {
	r, now := newRound(t)
	here := []string{"p1", "p2"}
	seen := map[string]bool{}
	for n := 1; n <= QuestionsPerRound; n++ {
		q := viewOf(r, "p1").Question
		if seen[q] {
			t.Errorf("repeated question %q", q)
		}
		seen[q] = true
		for _, id := range here {
			if err := send(r, id, n, r.asked[r.at].correct); err != nil {
				t.Fatal(err)
			}
		}
		if !r.Advance(here) {
			t.Fatal("waited for a player who is gone")
		}
		*now = now.Add(RevealTime)
		r.Advance(here)
	}
	if !r.Done(here) {
		t.Fatal("not done")
	}
	want := []rooms.Score{{PlayerID: "p1", Points: 500}, {PlayerID: "p2", Points: 500}, {PlayerID: "p3"}}
	if got := r.Scores(); !slices.Equal(got, want) {
		t.Errorf("scores %v", got)
	}
}

func TestOptionsAreShuffled(t *testing.T) {
	r, _ := newRound(t)
	var places [4]bool
	for range 20 {
		n, err := Game{}.NewRound(r.players, r.env)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range n.(*round).asked {
			places[a.correct] = true
			i := slices.IndexFunc(questions, func(q question) bool { return q.text == a.text })
			if a.options[a.correct] != questions[i].options[0] {
				t.Fatalf("wrong option marked correct for %q", a.text)
			}
		}
	}
	if places != [4]bool{true, true, true, true} {
		t.Errorf("correct answer places %v", places)
	}
}

func TestQuestions(t *testing.T) {
	if len(questions) < 150 {
		t.Errorf("only %d questions", len(questions))
	}
	seen := map[string]bool{}
	split := func(c rune) bool { return !unicode.IsLetter(c) }
	for _, q := range questions {
		if q.text == "" || len(q.text) > 100 || seen[strings.ToLower(q.text)] {
			t.Errorf("bad or repeated question %q", q.text)
		}
		seen[strings.ToLower(q.text)] = true
		options := map[string]bool{}
		for _, o := range q.options {
			if o == "" || len(o) > 40 || options[strings.ToLower(o)] {
				t.Errorf("bad or repeated option %q in %q", o, q.text)
			}
			options[strings.ToLower(o)] = true
		}
		for _, w := range strings.FieldsFunc(q.text+" "+strings.Join(q.options[:], " "), split) {
			if worksafe.Denied(strings.ToLower(w)) {
				t.Errorf("unsafe word %q in %q", w, q.text)
			}
		}
	}
}
