package readthedial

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

func send(r *round, id, format string, args ...any) error {
	return r.Move(id, json.RawMessage(fmt.Sprintf(format, args...)))
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func viewOf(r *round, id string) view { return r.View(id).(view) }

func TestPointsAndMedian(t *testing.T) {
	for d, want := range map[int]int{0: 4, 5: 4, 6: 3, 12: 3, 13: 2, 20: 2, 21: 0, 100: 0} {
		if got := points(d); got != want {
			t.Errorf("points(%d) = %d, want %d", d, got, want)
		}
	}
	for _, c := range []struct {
		in   []int
		want int
	}{{[]int{7}, 7}, {[]int{90, 10, 40}, 40}, {[]int{10, 21}, 16}, {[]int{0, 100, 60, 70}, 65}} {
		if got := median(c.in); got != c.want {
			t.Errorf("median(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestAWholeRound(t *testing.T) {
	r, _ := newRound(t)
	for turn := 1; turn <= Turns; turn++ {
		giver := ids[(turn-1)%len(ids)]
		others := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == giver })
		if got := viewOf(r, giver); got.Role != "giver" || got.Target == nil || got.ClueGiver.ID != giver {
			t.Fatalf("turn %d: giver sees %+v", turn, got)
		}
		for _, id := range append([]string{"watcher"}, others...) {
			b, err := json.Marshal(r.View(id))
			must(t, err)
			if strings.Contains(string(b), `"target"`) {
				t.Fatalf("turn %d: %s sees the target: %s", turn, id, b)
			}
		}
		must(t, send(r, giver, `{"turn":%d,"clue":"  Stand-up   meetings "}`, turn))
		if r.Advance(ids) {
			t.Fatal("locked with nobody happy")
		}
		must(t, send(r, others[0], `{"turn":%d,"marker":%d}`, turn, r.target))
		must(t, send(r, others[1], `{"turn":%d,"marker":%d,"happy":true}`, turn, r.target))
		v := viewOf(r, "watcher")
		if v.Role != "watcher" || v.Target != nil || v.Points != nil || v.Clue != "Stand-up meetings" ||
			len(v.Markers) != 2 || *v.Guess != r.target {
			t.Fatalf("turn %d: watcher sees %+v", turn, v)
		}
		if r.Advance(ids) {
			t.Fatal("locked with one still thinking")
		}
		must(t, send(r, others[0], `{"turn":%d,"marker":%d,"happy":true}`, turn, r.target))
		if !r.Advance(ids) {
			t.Fatal("not locked")
		}
		v = viewOf(r, "watcher")
		if v.Phase != phaseReveal || v.Target == nil || *v.Points != 4 || v.TeamPoints != 4*turn {
			t.Fatalf("turn %d: reveal %+v", turn, v)
		}
		if r.Done(ids) {
			t.Fatal("done before the reveal was seen")
		}
		must(t, send(r, "p1", `{"turn":%d,"next":true}`, turn))
	}
	if !r.Done(ids) || r.Advance(ids) {
		t.Fatal("round not over")
	}
	for _, s := range r.Scores() {
		if s.Points != 16 {
			t.Errorf("score %+v", s)
		}
	}
	if len(r.Scores()) != 3 || len(r.Highlights()) != 2 {
		t.Errorf("results %v %v", r.Scores(), r.Highlights())
	}
}

func TestMovingClearsHappy(t *testing.T) {
	r, _ := newRound(t)
	must(t, send(r, "p1", `{"turn":1,"clue":"x"}`))
	must(t, send(r, "p2", `{"turn":1,"marker":30,"happy":true}`))
	must(t, send(r, "p2", `{"turn":1,"marker":30}`)) // the same value again
	if !r.happy["p2"] {
		t.Error("an unchanged marker cleared happy")
	}
	must(t, send(r, "p2", `{"turn":1,"marker":31}`))
	if r.happy["p2"] {
		t.Error("still happy after moving")
	}
}

func TestBadMovesAreRefused(t *testing.T) {
	r, _ := newRound(t)
	check := func(id, move string, want error) {
		t.Helper()
		before, err := json.Marshal(r.View("p1"))
		must(t, err)
		if got := r.Move(id, json.RawMessage(move)); got != want {
			t.Errorf("%s %s: %v, want %v", id, move, got, want)
		}
		after, err := json.Marshal(r.View("p1"))
		must(t, err)
		if string(before) != string(after) {
			t.Errorf("%s %s changed the round", id, move)
		}
	}
	for _, bad := range []string{`nope`, `{}`, `{"turn":1}`, `{"turn":1,"clue":"a","next":true}`, `{"turn":1,"happy":true,"lock":true}`, `{"turn":1,"clue":"a","x":1}`, `{"turn":1,"clue":"   "}`, `{"turn":1,"clue":"` + strings.Repeat("a", MaxClue+1) + `"}`} {
		check("p1", bad, rooms.ErrInvalidMove)
	}
	check("p2", `{"turn":1,"clue":"a"}`, rooms.Error("not_clue_giver"))
	check("p1", `{"turn":2,"clue":"a"}`, rooms.Error("too_late"))
	check("p2", `{"turn":1,"marker":5}`, rooms.Error("too_late"))
	check("p2", `{"turn":1,"lock":true}`, rooms.Error("too_late"))
	check("p2", `{"turn":1,"next":true}`, rooms.Error("too_late"))
	must(t, send(r, "p1", `{"turn":1,"clue":"a"}`))
	check("p1", `{"turn":1,"clue":"b"}`, rooms.Error("too_late"))
	check("p1", `{"turn":1,"marker":5}`, rooms.Error("clue_giver_waits"))
	check("p1", `{"turn":1,"lock":true}`, rooms.Error("clue_giver_waits"))
	check("p2", `{"turn":1,"lock":true}`, rooms.Error("no_markers"))
	check("p2", `{"turn":1,"marker":-1}`, rooms.ErrInvalidMove)
	check("p2", `{"turn":1,"marker":101}`, rooms.ErrInvalidMove)
	check("p2", `{"turn":1,"marker":1.5}`, rooms.ErrInvalidMove)
	must(t, send(r, "p2", `{"turn":1,"marker":0}`))
	must(t, send(r, "p3", `{"turn":1,"lock":true}`))
	check("p3", `{"turn":1,"lock":true}`, rooms.Error("too_late"))
}

func TestNobodyDoingAnythingStillEnds(t *testing.T) {
	r, now := newRound(t)
	steps := 0
	for !r.Done(ids) {
		if r.Advance(ids) {
			t.Fatalf("advanced early at step %d", steps)
		}
		*now = now.Add(ClueTime)
		if !r.Advance(ids) {
			t.Fatalf("stuck at step %d", steps)
		}
		if steps++; steps > 3*Turns {
			t.Fatal("never done")
		}
	}
	// Each turn: the clue times out, then the player it was handed to, then the reveal.
	if steps != 3*Turns || r.team != 0 || len(r.Highlights()) != 1 {
		t.Errorf("steps %d, team %d, %v", steps, r.team, r.Highlights())
	}
}

func TestTimeoutHandsTheTurnOverOnce(t *testing.T) {
	r, now := newRound(t)
	*now = now.Add(ClueTime)
	r.Advance(ids)
	v := viewOf(r, "p2")
	if v.Turn != 1 || v.Role != "giver" || !v.HandedOver || v.Target == nil || v.SecondsLeft != 60 {
		t.Fatalf("handed over: %+v", v)
	}
	if got := viewOf(r, "p1"); got.Role != "guesser" || got.Target != nil {
		t.Errorf("first giver sees %+v", got)
	}
	*now = now.Add(ClueTime)
	r.Advance(ids)
	if v = viewOf(r, "p1"); v.Phase != phaseReveal || !v.Skipped || *v.Points != 0 {
		t.Errorf("skipped: %+v", v)
	}
	*now = now.Add(RevealTime)
	r.Advance(ids)
	if v = viewOf(r, "p1"); v.Turn != 2 || v.ClueGiver.ID != "p2" || v.Skipped || v.HandedOver {
		t.Errorf("second turn: %+v", v)
	}
}

func TestAwayPlayersAreNotWaitedFor(t *testing.T) {
	r, _ := newRound(t)
	r.Advance([]string{"p1", "p3"})
	if viewOf(r, "p1").ClueGiver.ID != "p1" {
		t.Fatal("moved on from a present giver")
	}
	if !r.Advance([]string{"p3"}) || viewOf(r, "p3").ClueGiver.ID != "p3" {
		t.Fatal("away giver kept the turn")
	}
	must(t, send(r, "p3", `{"turn":1,"clue":"a"}`))
	must(t, send(r, "p2", `{"turn":1,"marker":80}`))
	must(t, send(r, "p1", `{"turn":1,"marker":20,"happy":true}`))
	if !r.Advance([]string{"p1", "p3"}) {
		t.Fatal("waited for a player who is gone")
	}
	if v := viewOf(r, "p1"); *v.Guess != 50 {
		t.Errorf("a dropped player's marker counts: %+v", v)
	}
}

func TestGuessTimesOutWithoutMarkers(t *testing.T) {
	r, now := newRound(t)
	must(t, send(r, "p1", `{"turn":1,"clue":"a"}`))
	*now = now.Add(GuessTime)
	r.Advance(ids)
	if v := viewOf(r, "p1"); v.Phase != phaseReveal || v.Guess != nil || *v.Points != 0 || v.Skipped {
		t.Errorf("%+v", v)
	}
}

func TestScales(t *testing.T) {
	if len(scales) < 100 {
		t.Errorf("only %d scales", len(scales))
	}
	seen := map[string]bool{}
	for _, s := range scales {
		a, b := strings.ToLower(s[0]), strings.ToLower(s[1])
		key, reversed := a+"|"+b, b+"|"+a
		if a == "" || b == "" || a == b || seen[key] || seen[reversed] || len(a) > 30 || len(b) > 30 {
			t.Errorf("bad or repeated scale %v", s)
		}
		seen[key] = true
		for _, w := range strings.FieldsFunc(a+" "+b, func(c rune) bool { return !unicode.IsLetter(c) }) {
			if worksafe.Denied(w) {
				t.Errorf("unsafe word in %v", s)
			}
		}
	}
}
