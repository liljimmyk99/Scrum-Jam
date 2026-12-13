package categories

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

// newRound starts a round whose letter is fixed to S.
func newRound(t *testing.T) (*round, *time.Time) {
	t.Helper()
	now := time.Unix(1000, 0)
	env := rooms.Env{Now: func() time.Time { return now }, Rand: rand.New(rand.NewPCG(1, 2))}
	r, err := Game{}.NewRound([]rooms.Player{{ID: "p1", Name: "Ann"}, {ID: "p2", Name: "Bo"}, {ID: "p3", Name: "Cy"}}, env)
	if err != nil {
		t.Fatal(err)
	}
	rr := r.(*round)
	rr.letter = "S"
	rr.Advance(ids) // as the hub does, straight after the start
	return rr, &now
}

func write(t *testing.T, r *round, id string, done bool, answers ...string) {
	t.Helper()
	all := make([]string, CategoriesPerRound)
	copy(all, answers)
	b, _ := json.Marshal(map[string]any{"turn": 1, "answers": all, "done": done})
	if err := r.Move(id, b); err != nil {
		t.Fatalf("write %s: %v", id, err)
	}
}

func move(r *round, id, m string) error { return r.Move(id, json.RawMessage(m)) }

func challenge(r *round, id string, category int, player string, on bool) error {
	return move(r, id, fmt.Sprintf(`{"turn":2,"challenge":{"category":%d,"player":%q,"on":%t}}`, category, player, on))
}

func viewOf(r *round, id string) view { return r.View(id).(view) }

func statuses(v view, category int) (out []string) {
	for _, a := range v.Answers[category] {
		out = append(out, a.Status)
	}
	return out
}

func points(r *round) (out []int) {
	for _, s := range r.Scores() {
		out = append(out, s.Points)
	}
	return out
}

func TestAWholeRound(t *testing.T) {
	r, now := newRound(t)
	write(t, r, "p1", true, "Swift", "The Spatula", "Slow wifi", "a Sofa", "Sushi")
	write(t, r, "p2", true, "Scala", "spatulas!", "Banana", "a sofas", "")

	v := viewOf(r, "p3")
	raw, _ := json.Marshal(v)
	if v.Phase != "write" || v.Ready != 2 || v.Answers != nil || strings.Contains(string(raw), "Swift") ||
		slices.ContainsFunc(v.YourAnswers, func(a string) bool { return a != "" }) {
		t.Fatalf("p3 sees %s", raw)
	}
	if v := viewOf(r, "watcher"); v.YourAnswers != nil || v.Answers != nil {
		t.Fatalf("watcher sees %+v", v)
	}
	if r.Advance(ids) {
		t.Fatal("judged with one still writing")
	}
	write(t, r, "p3", true, "Smalltalk", "  Sieve ", "S", "Stockholm", "Sushi")
	if !r.Advance(ids) {
		t.Fatal("not judged once all are done")
	}

	v = viewOf(r, "p1")
	if v.Phase != "judge" || v.Turn != 2 || v.Ready != 0 || v.SecondsLeft != 60 {
		t.Fatalf("judging: %+v", v)
	}
	for c, want := range [][]string{
		{"ok", "ok", "ok"}, {"match", "match", "ok"}, {"ok", "letter", "ok"}, {"match", "match", "ok"}, {"match", "match"},
	} {
		if got := statuses(v, c); !slices.Equal(got, want) {
			t.Errorf("category %d: %v, want %v", c, got, want)
		}
	}
	if v.Answers[1][2].Text != "Sieve" || v.Answers[0][0].Needed != 2 {
		t.Errorf("answers: %+v", v.Answers[1])
	}

	// One of two is not more than half; two of two is.
	if err := challenge(r, "p2", 0, "p1", true); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"p1", "p2"} {
		if err := challenge(r, id, 2, "p3", true); err != nil {
			t.Fatal(err)
		}
	}
	// A change of mind is taken back.
	_ = challenge(r, "p1", 0, "p3", true)
	_ = challenge(r, "p2", 0, "p3", true)
	_ = challenge(r, "p2", 0, "p3", false)
	v = viewOf(r, "p2")
	if !v.Answers[0][0].Challenged || v.Answers[0][0].Challenges != 1 || v.Answers[0][2].Challenged {
		t.Errorf("p2 sees %+v", v.Answers[0])
	}
	if viewOf(r, "p3").Answers[0][0].Challenged {
		t.Error("p3 is shown another player's challenge as their own")
	}

	for _, id := range ids {
		if err := move(r, id, `{"turn":2,"confirm":true}`); err != nil {
			t.Fatal(err)
		}
	}
	if !r.Advance(ids) {
		t.Fatal("no result once all confirmed")
	}
	v = viewOf(r, "p3")
	if v.Phase != "result" || v.Answers[2][2].Status != "challenged" || v.Answers[0][0].Status != "ok" {
		t.Errorf("result: %+v", v.Answers)
	}
	// p1: Swift, Slow wifi. p2: Scala. p3: Smalltalk, Sieve, Stockholm.
	if got := points(r); !slices.Equal(got, []int{20, 10, 30}) {
		t.Errorf("points %v", got)
	}
	if r.Done(ids) {
		t.Fatal("done before the result was seen")
	}
	*now = now.Add(ResultTime)
	if !r.Advance(ids) || !r.Done(ids) || r.Advance(ids) {
		t.Fatal("round not over")
	}
	if h := r.Highlights(); len(h) != 1 || h[0].Label != "Great minds" {
		t.Errorf("highlights %+v", h)
	}
}

func TestTimersEndARoundWithNobodyDoingAnything(t *testing.T) {
	r, now := newRound(t)
	for _, d := range []time.Duration{WriteTime, JudgeTime, ResultTime} {
		if r.Done(ids) || r.Advance(ids) {
			t.Fatal("moved early")
		}
		*now = now.Add(d)
		if !r.Advance(ids) {
			t.Fatal("timer did not advance")
		}
	}
	if !r.Done(ids) || !slices.Equal(points(r), []int{0, 0, 0}) || r.Highlights() != nil {
		t.Errorf("end: %v", points(r))
	}
}

func TestSavedAnswersSurviveTheTimer(t *testing.T) {
	r, now := newRound(t)
	write(t, r, "p1", false, "Spoon")
	*now = now.Add(WriteTime)
	r.Advance(ids)
	if a := viewOf(r, "p2").Answers[0]; len(a) != 1 || a[0].Text != "Spoon" {
		t.Errorf("answers %+v", a)
	}
}

func TestDroppedPlayersAreNotWaitedFor(t *testing.T) {
	r, _ := newRound(t)
	here := []string{"p1", "p2"}
	write(t, r, "p1", true, "Swift")
	write(t, r, "p2", true, "Scala")
	if r.Advance(ids) {
		t.Fatal("did not wait for p3")
	}
	if !r.Advance(here) {
		t.Fatal("waited for a player who is gone")
	}
	// With p3 gone, one other player is all there is to challenge p1.
	if err := challenge(r, "p2", 0, "p1", true); err != nil {
		t.Fatal(err)
	}
	if a := viewOf(r, "p2").Answers[0][0]; a.Needed != 1 || a.Challenges != 1 {
		t.Errorf("tally %+v", a)
	}
	_ = move(r, "p1", `{"turn":2,"confirm":true}`)
	_ = move(r, "p2", `{"turn":2,"confirm":true}`)
	r.Advance(here)
	if got := points(r); !slices.Equal(got, []int{0, 10, 0}) {
		t.Errorf("points %v", got)
	}
	if err := move(r, "p1", `{"turn":3,"next":true}`); err != nil || !r.Done(here) {
		t.Errorf("next: %v", err)
	}
}

func TestBadMovesAreRefused(t *testing.T) {
	r, _ := newRound(t)
	write(t, r, "p1", false, "Swift")
	long := strings.Repeat("s", MaxAnswer+1)
	for _, bad := range []string{
		`nope`, `{}`, `{"turn":1}`, `{"turn":1,"answers":["a"],"done":false}`, `{"turn":1,"answers":["","","","",""]}`,
		`{"turn":1,"done":true}`, `{"turn":1,"answers":["` + long + `","","","",""],"done":false}`,
		`{"turn":1,"answers":["","","","",""],"done":false,"confirm":true}`, `{"turn":1,"confirm":true,"x":1}`,
	} {
		if err := move(r, "p1", bad); err != rooms.ErrInvalidMove {
			t.Errorf("%s: %v", bad, err)
		}
	}
	for _, early := range []string{`{"turn":2,"confirm":true}`, `{"turn":1,"confirm":true}`, `{"turn":3,"next":true}`} {
		if err := move(r, "p1", early); err != errTooLate {
			t.Errorf("%s: %v", early, err)
		}
	}
	if err := move(r, "w", `{"turn":1,"answers":["","","","",""],"done":true}`); err != rooms.ErrNotPlaying {
		t.Errorf("watcher: %v", err)
	}
	if got := viewOf(r, "p1"); got.YourAnswers[0] != "Swift" || got.YouReady {
		t.Errorf("a refused move changed %+v", got)
	}

	write(t, r, "p2", true, "Banana")
	write(t, r, "p1", true, "Swift", "​​") // nothing visible is no answer
	write(t, r, "p3", true)
	r.Advance(ids)
	if v := viewOf(r, "p1"); len(v.Answers[1]) != 0 {
		t.Errorf("invisible answer listed: %+v", v.Answers[1])
	}
	for _, c := range []struct {
		category int
		player   string
	}{{0, "p1"}, {0, "p2"}, {0, "p3"}, {0, "zz"}, {-1, "p3"}, {5, "p3"}} {
		if err := challenge(r, "p1", c.category, c.player, true); err != rooms.ErrInvalidMove {
			t.Errorf("challenge %v: %v", c, err)
		}
	}
	if err := move(r, "p1", `{"turn":1,"answers":["","","","",""],"done":false}`); err != errTooLate {
		t.Errorf("late answers: %v", err)
	}
}

func TestMatching(t *testing.T) {
	for _, pair := range [][2]string{
		{"Sofa", "a sofa"}, {"The Sun", "sun"}, {"Wi-Fi", "wifi"}, {"spoon", "Spoons"}, {"sandwich", "Sandwiches"},
		{"berry", "berries"}, {"potato", "potatoes"}, {"an apple", "Apples"}, {"pie", "pies"}, {"'snack'", "snack"},
	} {
		if !same(matchKey(pair[0]), matchKey(pair[1])) {
			t.Errorf("%q should match %q", pair[0], pair[1])
		}
	}
	for _, pair := range [][2]string{{"not", "notes"}, {"Sand", "Sandal"}, {"apple", "ant"}, {"A-team", "team"}} {
		if same(matchKey(pair[0]), matchKey(pair[1])) {
			t.Errorf("%q should not match %q", pair[0], pair[1])
		}
	}
	for answer, want := range map[string]bool{
		"Sofa": true, "a sofa": true, "The Simpsons": true, "\"Soup\"": true, "the": false, "Apple": false, "!!!": false,
	} {
		if startsWith(answer, "S") != want {
			t.Errorf("startsWith(%q) = %v", answer, !want)
		}
	}
	// The article itself does not earn the letter.
	if startsWith("a banana", "A") || !startsWith("An ant", "A") || !startsWith("The", "T") {
		t.Error("articles")
	}
}

func TestContent(t *testing.T) {
	if len(categories) < 80 {
		t.Errorf("only %d categories", len(categories))
	}
	seen := map[string]bool{}
	for _, c := range categories {
		key := strings.ToLower(c)
		if c != strings.TrimSpace(c) || c == "" || len(c) > 60 || seen[key] {
			t.Errorf("bad or repeated category %q", c)
		}
		seen[key] = true
		for _, w := range strings.FieldsFunc(c, func(r rune) bool { return !unicode.IsLetter(r) }) {
			if worksafe.Denied(w) {
				t.Errorf("unsafe word in %q", c)
			}
		}
	}
	if strings.ContainsAny(letters, "JKQUVXYZ") {
		t.Error("hard letter offered")
	}
}
