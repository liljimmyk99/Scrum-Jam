package oneclueeach

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

var ids = []string{"p1", "p2", "p3", "p4"}

func newRound(t *testing.T) (*round, *time.Time) {
	t.Helper()
	now := time.Unix(1000, 0)
	env := rooms.Env{Now: func() time.Time { return now }, Rand: rand.New(rand.NewPCG(1, 2))}
	players := []rooms.Player{{ID: "p1", Name: "Ann"}, {ID: "p2", Name: "Bo"}, {ID: "p3", Name: "Cy"}, {ID: "p4", Name: "Di"}}
	r, err := Game{}.NewRound(players, env)
	if err != nil {
		t.Fatal(err)
	}
	rr := r.(*round)
	for i := range rr.words { // words the tests know
		rr.words[i] = []string{"SPRINT", "CASTLE", "BERRY", "TRAIN", "LAMP"}[i]
	}
	return rr, &now
}

func move(r *round, id, format string, args ...any) error {
	return r.Move(id, json.RawMessage(fmt.Sprintf(format, args...)))
}

func mustMove(t *testing.T, r *round, id, format string, args ...any) {
	t.Helper()
	if err := move(r, id, format, args...); err != nil {
		t.Fatalf("%s %s: %v", id, fmt.Sprintf(format, args...), err)
	}
}

func viewOf(r *round, id string) view { return r.View(id).(view) }

func jsonOf(t *testing.T, r *round, id string) string {
	t.Helper()
	b, err := json.Marshal(r.View(id))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCluesAreHiddenThenMatchesRemoved(t *testing.T) {
	r, _ := newRound(t)
	mustMove(t, r, "p2", `{"turn":1,"clue":"race"}`)
	mustMove(t, r, "p3", `{"turn":1,"clue":"Fast!"}`)
	if r.Advance(ids) {
		t.Fatal("closed with one clue still to come")
	}
	for _, id := range []string{"p1", "p4", "watcher"} {
		got := jsonOf(t, r, id)
		if strings.Contains(got, "race") || strings.Contains(got, "Fast") || viewOf(r, id).Clues != nil {
			t.Errorf("%s sees %s", id, got)
		}
		if id != "p4" && strings.Contains(strings.ToUpper(got), "SPRINT") {
			t.Errorf("%s sees the word: %s", id, got)
		}
	}
	if v := viewOf(r, "p4"); v.Word != "SPRINT" || v.CluesIn != 2 || v.ClueGivers != 3 {
		t.Errorf("clue giver sees %+v", v)
	}
	mustMove(t, r, "p4", `{"turn":1,"clue":"fasts"}`)
	if !r.Advance(ids) || r.phase != phaseGuess {
		t.Fatal("clue phase not over")
	}
	for _, id := range []string{"p1", "watcher"} {
		got := jsonOf(t, r, id)
		if strings.Contains(strings.ToLower(got), "fast") || strings.Contains(strings.ToUpper(got), "SPRINT") {
			t.Errorf("%s sees %s", id, got)
		}
		want := []shownClue{{ID: "p2", Name: "Bo", Text: "race"}, {ID: "p3", Name: "Cy", Removed: true}, {ID: "p4", Name: "Di", Removed: true}}
		if c := viewOf(r, id).Clues; !slices.Equal(c, want) {
			t.Errorf("%s clues %+v", id, c)
		}
	}
	if c := viewOf(r, "p2").Clues; c[1].Text != "Fast!" || c[1].Why != whyMatched {
		t.Errorf("clue giver clues %+v", c)
	}
}

func TestAWholeRoundToScores(t *testing.T) {
	r, _ := newRound(t)
	guesses := []string{"sprint", "house", "Berries", "", "lamps"}
	for i, guess := range guesses {
		turn := i + 1
		g := r.guesser().ID
		if g != ids[i%len(ids)] {
			t.Fatalf("turn %d guesser %s", turn, g)
		}
		for _, id := range ids {
			if id != g {
				mustMove(t, r, id, `{"turn":%d,"clue":"%s"}`, turn, "hint"+id)
			}
		}
		if !r.Advance(ids) {
			t.Fatal("clues")
		}
		if guess == "" {
			mustMove(t, r, g, `{"turn":%d,"pass":true}`, turn)
		} else {
			mustMove(t, r, g, `{"turn":%d,"guess":"%s"}`, turn, guess)
		}
		if v := viewOf(r, g); v.Word == "" || v.Result == "" || v.Guess != guess {
			t.Errorf("turn %d reveal %+v", turn, v)
		}
		if r.Done(ids) {
			t.Fatal("done before the last reveal was left")
		}
		mustMove(t, r, "p2", `{"turn":%d,"next":true}`, turn)
	}
	if !r.Done(ids) || r.Advance(ids) {
		t.Fatal("not over")
	}
	for _, s := range r.Scores() {
		if s.Points != 3 {
			t.Errorf("scores %v", r.Scores())
		}
	}
	if len(r.Scores()) != 4 || r.Highlights()[0].Text != "3 of 5" {
		t.Errorf("%v %v", r.Scores(), r.Highlights())
	}
}

func TestTimersRunTheWholeRound(t *testing.T) {
	r, now := newRound(t)
	for range TurnsPerRound {
		for _, d := range []time.Duration{ClueTime, GuessTime, RevealTime} {
			if r.Done(ids) || r.Advance(ids) {
				t.Fatal("moved early")
			}
			*now = now.Add(d)
			if !r.Advance(ids) {
				t.Fatal("did not move")
			}
		}
	}
	if !r.Done(ids) {
		t.Error("round not over")
	}
}

func TestAbsentPlayers(t *testing.T) {
	r, now := newRound(t)
	// A clue giver who is gone is not waited for.
	mustMove(t, r, "p2", `{"turn":1,"clue":"race"}`)
	mustMove(t, r, "p3", `{"turn":1,"clue":"run"}`)
	if !r.Advance([]string{"p1", "p2", "p3"}) || r.phase != phaseGuess {
		t.Fatal("waited for a clue giver who is gone")
	}
	// A guesser who drops is skipped.
	if !r.Advance([]string{"p2", "p3"}) || r.result != resultAway {
		t.Fatal("waited for the guesser")
	}
	mustMove(t, r, "p3", `{"turn":1,"next":true}`)
	// So is one who is away when the clues close.
	mustMove(t, r, "p1", `{"turn":2,"clue":"moat"}`)
	if !r.Advance([]string{"p1"}) || r.result != resultAway {
		t.Fatal("turn with an absent guesser did not end")
	}
	mustMove(t, r, "p1", `{"turn":2,"next":true}`)
	// With only the guesser here the clue timer decides.
	if r.Advance([]string{"p3"}) {
		t.Fatal("closed clues with no clue giver")
	}
	*now = now.Add(ClueTime)
	if !r.Advance([]string{"p3"}) || r.phase != phaseGuess {
		t.Fatal("timer did not close the clues")
	}
}

func TestBadMovesAreRefused(t *testing.T) {
	r, _ := newRound(t)
	long := strings.Repeat("a", MaxLength+1)
	for _, c := range []struct {
		id, move string
		want     error
	}{
		{"p2", `nope`, rooms.ErrInvalidMove},
		{"p2", `{"turn":1}`, rooms.ErrInvalidMove},
		{"p2", `{"turn":1,"clue":"a","next":true}`, rooms.ErrInvalidMove},
		{"p2", `{"turn":1,"clue":"a","x":1}`, rooms.ErrInvalidMove},
		{"p2", `{"turn":1,"clue":"  "}`, rooms.ErrInvalidMove},
		{"p2", `{"turn":1,"clue":"` + long + `"}`, rooms.ErrInvalidMove},
		{"p2", `{"turn":1,"clue":"two words"}`, rooms.Error("one_word")},
		{"p2", `{"turn":1,"clue":"?!"}`, rooms.Error("one_word")},
		{"p1", `{"turn":1,"clue":"race"}`, rooms.Error("not_your_job")},
		{"p2", `{"turn":2,"clue":"race"}`, rooms.Error("too_late")},
		{"p1", `{"turn":1,"guess":"race"}`, rooms.Error("too_late")},
		{"p1", `{"turn":1,"next":true}`, rooms.Error("too_late")},
	} {
		if err := r.Move(c.id, json.RawMessage(c.move)); err != c.want {
			t.Errorf("%s %s: %v", c.id, c.move, err)
		}
	}
	if len(r.clues) != 0 {
		t.Error("a refused move changed the round")
	}
	for _, id := range []string{"p2", "p3", "p4"} {
		mustMove(t, r, id, `{"turn":1,"clue":"x%s"}`, id)
	}
	r.Advance(ids)
	if err := move(r, "p2", `{"turn":1,"guess":"race"}`); err != rooms.Error("not_your_job") {
		t.Errorf("guess by a clue giver: %v", err)
	}
	if err := move(r, "p2", `{"turn":1,"clue":"late"}`); err != rooms.Error("too_late") {
		t.Errorf("late clue: %v", err)
	}
	if err := move(r, "p1", `{"turn":1,"guess":"!"}`); err != rooms.ErrInvalidMove || r.phase != phaseGuess {
		t.Errorf("empty guess: %v", err)
	}
}

func TestMatching(t *testing.T) {
	for _, p := range [][2]string{{"Race", "race."}, {"cat", "Cats"}, {"box", "boxes"}, {"berry", "berries"}, {"ice-cream", "icecream"}} {
		if !samePlural(key(p[0]), key(p[1])) {
			t.Errorf("%v should match", p)
		}
	}
	for _, p := range [][2]string{{"on", "ones"}, {"car", "care"}, {"a", "as"}, {"plan", "planet"}} {
		if samePlural(p[0], p[1]) {
			t.Errorf("%v should not match", p)
		}
	}
	for _, p := range [][2]string{{"sprinting", "sprint"}, {"baker", "bake"}, {"running", "run"}, {"rain", "rainy"}, {"garden", "gardener"}} {
		if !formOf(p[0], p[1]) {
			t.Errorf("%v should be forms", p)
		}
	}
	for _, p := range [][2]string{{"rainbow", "rain"}, {"cart", "car"}, {"planet", "plane"}} {
		if formOf(p[0], p[1]) {
			t.Errorf("%v should not be forms", p)
		}
	}
	r, _ := newRound(t)
	mustMove(t, r, "p2", `{"turn":1,"clue":"Sprints"}`)
	r.Advance([]string{"p1", "p2"})
	if c := viewOf(r, "p1").Clues; len(c) != 1 || !c[0].Removed || c[0].Text != "" || c[0].Why != "" {
		t.Errorf("the secret word as a clue: %+v", c)
	}
	if c := viewOf(r, "p3").Clues; c[0].Why != whySecret {
		t.Errorf("why: %+v", c)
	}
}

func TestWords(t *testing.T) {
	if len(words) < 400 {
		t.Errorf("only %d words", len(words))
	}
	shape := regexp.MustCompile(`^[A-Z]{2,24}$`)
	seen := map[string]bool{}
	for _, w := range words {
		if !shape.MatchString(w) || seen[w] || worksafe.Denied(w) {
			t.Errorf("bad or repeated word %q", w)
		}
		seen[w] = true
	}
}
