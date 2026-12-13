package quickpolls

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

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

func vote(r *round, id string, poll, side int) error {
	return r.Move(id, json.RawMessage(fmt.Sprintf(`{"poll":%d,"vote":%d}`, poll, side)))
}

func viewOf(r *round, id string) view { return r.View(id).(view) }

func TestVotesStayHiddenUntilAllAreIn(t *testing.T) {
	r, _ := newRound(t)
	if err := vote(r, "p1", 1, 0); err != nil {
		t.Fatal(err)
	}
	if r.Advance(ids) {
		t.Fatal("revealed with two still to vote")
	}
	v := viewOf(r, "p2")
	if v.Revealed || v.Results != nil || v.YourVote != nil || v.VotesIn != 1 {
		t.Errorf("another player sees %+v", v)
	}
	if err := vote(r, "p1", 1, 1); err != nil { // a change of mind
		t.Fatal(err)
	}
	_ = vote(r, "p2", 1, 1)
	_ = vote(r, "p3", 1, 0)
	if !r.Advance(ids) {
		t.Fatal("not revealed")
	}
	v = viewOf(r, "p3")
	if !v.Revealed || len(v.Results[0]) != 1 || len(v.Results[1]) != 2 {
		t.Errorf("reveal: %+v", v)
	}
	got := r.Scores()
	want := []rooms.Score{{PlayerID: "p1", Points: 10}, {PlayerID: "p2", Points: 10}, {PlayerID: "p3"}}
	if !slices.Equal(got, want) {
		t.Errorf("scores %v", got)
	}
}

func TestMovesForTheWrongMomentAreRefused(t *testing.T) {
	r, _ := newRound(t)
	for _, bad := range []string{`{}`, `{"poll":1}`, `{"poll":1,"vote":2}`, `{"poll":1,"vote":-1}`, `{"poll":1,"vote":0,"next":true}`, `{"poll":1,"vote":0,"x":1}`, `nope`} {
		if err := r.Move("p1", json.RawMessage(bad)); err != rooms.ErrInvalidMove {
			t.Errorf("%s: %v", bad, err)
		}
	}
	if err := r.Move("p1", json.RawMessage(`{"poll":1,"next":true}`)); err != rooms.Error("too_late") {
		t.Errorf("next while voting: %v", err)
	}
	if err := vote(r, "p1", 2, 0); err != rooms.Error("too_late") {
		t.Errorf("vote for another poll: %v", err)
	}
}

func TestTimersRunTheWholeRound(t *testing.T) {
	r, now := newRound(t)
	for i := range 2 * PollsPerRound {
		if r.Done(ids) {
			t.Fatalf("done after %d steps", i)
		}
		if r.Advance(ids) {
			t.Fatalf("advanced before the deadline at step %d", i)
		}
		*now = now.Add(VoteTime)
		if !r.Advance(ids) {
			t.Fatalf("step %d did not advance", i)
		}
	}
	if !r.Done(ids) || r.Advance(ids) {
		t.Error("round not over")
	}
	if len(r.Highlights()) != 0 {
		t.Error("highlight without votes")
	}
}

func TestDroppedPlayerIsNotWaitedFor(t *testing.T) {
	r, _ := newRound(t)
	_ = vote(r, "p1", 1, 0)
	_ = vote(r, "p2", 1, 0)
	if !r.Advance([]string{"p1", "p2"}) {
		t.Error("waited for a player who is gone")
	}
}

func TestPolls(t *testing.T) {
	if len(polls) < 90 {
		t.Errorf("only %d polls", len(polls))
	}
	seen := map[poll]bool{}
	for _, p := range polls {
		if p[0] == "" || p[1] == "" || p[0] == p[1] || seen[p] {
			t.Errorf("bad or repeated poll %v", p)
		}
		seen[p] = true
		for _, w := range strings.Fields(p.question()) {
			if worksafe.Denied(strings.Trim(w, "?,")) {
				t.Errorf("unsafe word in %q", p.question())
			}
		}
	}
}
