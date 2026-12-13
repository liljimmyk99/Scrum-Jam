package teamclues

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

// p1, p3, p5 are Blue; p2, p4, p6 are Orange. p1 and p2 give clues, p3 and p4
// pick.
var ids = []string{"p1", "p2", "p3", "p4", "p5", "p6"}

func newRound(t *testing.T) (*round, *time.Time) {
	t.Helper()
	now := time.Unix(1000, 0)
	env := rooms.Env{Now: func() time.Time { return now }, Rand: rand.New(rand.NewPCG(1, 2))}
	var players []rooms.Player
	for i, id := range ids {
		players = append(players, rooms.Player{ID: id, Name: fmt.Sprintf("Name%d", i+1)})
	}
	r, err := Game{}.NewRound(players, env)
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

// find is a hidden tile of a color.
func find(r *round, color int) int {
	for i, tl := range r.tiles {
		if tl.color == color && !tl.revealed {
			return i
		}
	}
	panic("none left")
}

func without(gone ...string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(gone, id) })
}

func giveClue(t *testing.T, r *round, count int) {
	t.Helper()
	must(t, send(r, r.teams[r.team].giver, `{"turn":%d,"clue":"zzz","count":%d}`, r.turn, count))
}

func TestTeamsAndGrid(t *testing.T) {
	r, _ := newRound(t)
	if !slices.Equal(r.teams[blue].members, []string{"p1", "p3", "p5"}) || r.teams[orange].giver != "p2" || r.teams[orange].picker != "p4" {
		t.Errorf("teams %+v", r.teams)
	}
	if r.left(r.starting) != 9 || r.left(1-r.starting) != 8 || r.left(neutral) != 8 {
		t.Errorf("key: %d %d %d", r.left(blue), r.left(orange), r.left(neutral))
	}
}

func TestAWholeRound(t *testing.T) {
	r, now := newRound(t)
	start := r.starting
	for r.phase != phaseOver {
		if r.team != start {
			*now = now.Add(ClueTime)
			r.Advance(ids)
			continue
		}
		if r.phase == phaseClue {
			giveClue(t, r, 9)
		}
		must(t, send(r, r.teams[r.team].picker, `{"turn":%d,"guess":%d}`, r.turn, find(r, start)))
	}
	v := viewOf(r, "watcher")
	if v.Winner != colorNames[start] || v.Teams[start].Left != 0 {
		t.Fatalf("winner %q", v.Winner)
	}
	for _, tl := range v.Tiles {
		if tl.Color == "" && tl.Key == "" {
			t.Fatal("key not shown at the end")
		}
	}
	if r.Done(ids) || r.Advance(ids) {
		t.Fatal("done before the key was shown")
	}
	*now = now.Add(EndTime)
	if !r.Advance(ids) || !r.Done(ids) {
		t.Fatal("not done")
	}
	for _, s := range r.Scores() {
		want := 0
		if r.teamOf(s.PlayerID) == start {
			want = WinScore + StartWords*WordScore
		}
		if s.Points != want {
			t.Errorf("%s: %d, want %d", s.PlayerID, s.Points, want)
		}
	}
	if h := r.Highlights(); len(h) != 1 || h[0].Label != "Winning team" {
		t.Errorf("highlights %v", h)
	}
}

func TestOnlyClueGiversSeeTheKey(t *testing.T) {
	r, _ := newRound(t)
	for _, id := range append(slices.Clone(ids), "watcher") {
		keys := 0
		for _, tl := range viewOf(r, id).Tiles {
			if tl.Key != "" {
				keys++
			}
			if tl.Color != "" {
				t.Fatalf("%s sees a color before any guess", id)
			}
		}
		want := 0
		if id == "p1" || id == "p2" {
			want = GridSize
		}
		if keys != want {
			t.Errorf("%s sees %d keys", id, keys)
		}
		data, err := json.Marshal(r.View(id))
		must(t, err)
		if want == 0 && strings.Contains(string(data), `"key"`) {
			t.Errorf("%s: key in JSON", id)
		}
	}
}

func TestSuggestionsStayWithTheTeam(t *testing.T) {
	r, _ := newRound(t)
	giveClue(t, r, 2)
	helper := r.teams[r.team].members[2]
	for _, i := range []int{0, 1, 2, 3} {
		must(t, send(r, helper, `{"turn":1,"suggest":%d}`, i))
	}
	if got := r.suggested[helper]; !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("suggested %v", got)
	}
	must(t, send(r, helper, `{"turn":1,"suggest":2}`))
	v := viewOf(r, r.teams[r.team].picker)
	if len(v.Tiles[1].Suggestions) != 1 || v.Tiles[1].Mine || len(v.Tiles[2].Suggestions) != 0 {
		t.Errorf("picker sees %+v", v.Tiles[:4])
	}
	if !viewOf(r, helper).Tiles[1].Mine {
		t.Error("own suggestion not marked")
	}
	for _, id := range []string{r.teams[1-r.team].picker, r.teams[1-r.team].giver, "watcher"} {
		for _, tl := range viewOf(r, id).Tiles {
			if len(tl.Suggestions) != 0 {
				t.Errorf("%s sees suggestions", id)
			}
		}
	}
}

func TestTurnsEnd(t *testing.T) {
	r, _ := newRound(t)
	first := r.team
	giveClue(t, r, 1)
	picker := r.teams[first].picker
	must(t, send(r, picker, `{"turn":1,"guess":%d}`, find(r, first)))
	if r.turn != 1 {
		t.Fatal("turn over after one of two")
	}
	must(t, send(r, picker, `{"turn":1,"guess":%d}`, find(r, first)))
	if r.turn != 2 || r.team == first || r.last.reason != "used" {
		t.Fatalf("after count+1 guesses: turn %d %+v", r.turn, r.last)
	}
	for _, color := range []int{neutral, first} {
		turn, team := r.turn, r.team
		giveClue(t, r, 3)
		wrong := color
		if wrong == team {
			wrong = 1 - team
		}
		must(t, send(r, r.teams[team].picker, `{"turn":%d,"guess":%d}`, turn, find(r, wrong)))
		if r.turn != turn+1 || r.last.reason != "miss" {
			t.Fatalf("wrong color did not end the turn")
		}
	}
	turn := r.turn
	giveClue(t, r, 1)
	must(t, send(r, r.teams[r.team].picker, `{"turn":%d,"end":true}`, turn))
	if r.turn != turn+1 {
		t.Error("end turn")
	}
}

func TestBadMovesChangeNothing(t *testing.T) {
	r, _ := newRound(t)
	giver, picker := r.teams[r.team].giver, r.teams[r.team].picker
	other := r.teams[1-r.team].giver
	before, _ := json.Marshal(r.View(giver))
	check := func(id, m string, want rooms.Error) {
		t.Helper()
		if err := r.Move(id, json.RawMessage(m)); err != want {
			t.Errorf("%s by %s: %v", m, id, err)
		}
	}
	for _, bad := range []string{`nope`, `{}`, `{"turn":1}`, `{"turn":1,"x":1}`, `{"turn":1,"end":true,"guess":1}`, `{"turn":1,"end":true,"count":2}`} {
		check(giver, bad, rooms.ErrInvalidMove)
	}
	for _, bad := range []string{`""`, `"two words"`, `"abcdefghijklmnopqrstuvwxy"`} {
		check(giver, `{"turn":1,"clue":`+bad+`,"count":1}`, "bad_clue")
	}
	check(giver, `{"turn":1,"clue":"zzz","count":0}`, "bad_clue")
	check(giver, `{"turn":1,"clue":"zzz","count":10}`, "bad_clue")
	check(giver, fmt.Sprintf(`{"turn":1,"clue":%q,"count":1}`, strings.ToLower(r.tiles[4].word)), "clue_on_grid")
	check(picker, `{"turn":1,"clue":"zzz","count":1}`, "not_your_role")
	check(other, `{"turn":1,"clue":"zzz","count":1}`, "not_your_role")
	check(picker, `{"turn":1,"guess":0}`, "too_late")
	check(giver, `{"turn":2,"clue":"zzz","count":1}`, "too_late")
	if after, _ := json.Marshal(r.View(giver)); string(after) != string(before) {
		t.Error("a refused move changed the round")
	}
	giveClue(t, r, 2)
	check(giver, `{"turn":1,"guess":0}`, "not_your_role")
	check(giver, `{"turn":1,"suggest":0}`, "not_your_role")
	check(picker, `{"turn":1,"suggest":0}`, "not_your_role")
	check(picker, `{"turn":1,"guess":25}`, rooms.ErrInvalidMove)
	check(picker, `{"turn":1,"guess":-1}`, rooms.ErrInvalidMove)
	i := find(r, r.team)
	must(t, send(r, picker, `{"turn":1,"guess":%d}`, i))
	check(picker, fmt.Sprintf(`{"turn":1,"guess":%d}`, i), "already_revealed")
}

func TestDroppedRolesAreHandedOn(t *testing.T) {
	r, _ := newRound(t)
	tm := &r.teams[r.team]
	giver, picker, third := tm.members[0], tm.members[1], tm.members[2]

	if !r.Advance(without(picker)) || tm.picker != third {
		t.Fatalf("picker: %+v", tm)
	}
	if !r.Advance(without(giver)) || tm.giver != picker {
		t.Fatalf("clue-giver: %+v", tm)
	}
	if viewOf(r, picker).Tiles[0].Key == "" {
		t.Error("new clue-giver has no key")
	}
	// The old clue-giver is back but has seen the key: never the picker.
	r.Advance(without(third))
	if tm.picker != third || viewOf(r, giver).Role != "sidelined" || viewOf(r, giver).Tiles[0].Key != "" {
		t.Errorf("former clue-giver: %+v", tm)
	}
	// And is the first to take the clues again.
	if !r.Advance(without(picker)) || tm.giver != giver {
		t.Errorf("clues back: %+v", tm)
	}
}

func TestThePickerIsNotMadeClueGiver(t *testing.T) {
	r, _ := newRound(t)
	tm := &r.teams[r.team]
	giver, picker := tm.giver, tm.picker
	r.Advance(without(giver, tm.members[2]))
	if tm.giver != giver || tm.picker != picker {
		t.Errorf("roles moved: %+v", tm)
	}
}

func TestTimersRunTheWholeRound(t *testing.T) {
	r, now := newRound(t)
	// Nobody on either team is there: only the timer moves.
	nobodyHere := []string{"gone"}
	for turn := 1; turn <= MaxTurns; turn++ {
		if r.turn != turn || r.phase == phaseOver {
			t.Fatalf("turn %d, want %d", r.turn, turn)
		}
		if r.Advance(nobodyHere) {
			t.Fatal("advanced early")
		}
		*now = now.Add(ClueTime)
		if !r.Advance(nobodyHere) {
			t.Fatal("did not advance")
		}
	}
	if r.phase != phaseOver {
		t.Fatal("no turn cap")
	}
	*now = now.Add(EndTime)
	r.Advance(nobodyHere)
	if !r.Done(nobodyHere) {
		t.Fatal("not done")
	}
	if v := viewOf(r, "p1"); v.Winner != colorNames[1-r.starting] {
		t.Errorf("fewer words left should win, got %q", v.Winner)
	}
}

func TestGuessPhaseTimesOut(t *testing.T) {
	r, now := newRound(t)
	giveClue(t, r, 1)
	*now = now.Add(GuessTime - time.Second)
	if r.Advance(ids) {
		t.Fatal("early")
	}
	*now = now.Add(time.Second)
	if !r.Advance(ids) || r.turn != 2 || r.last.reason != "time" {
		t.Error("guessing did not time out")
	}
}

func TestWords(t *testing.T) {
	if len(words) < 400 {
		t.Errorf("only %d words", len(words))
	}
	seen := map[string]bool{}
	for _, w := range words {
		if len(w) < 2 || len(w) > 10 || strings.Trim(w, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" || seen[w] || worksafe.Denied(w) {
			t.Errorf("bad or repeated word %q", w)
		}
		seen[w] = true
	}
}
