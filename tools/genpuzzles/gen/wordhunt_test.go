package gen

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordhunt"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordvec"
)

// The tests use only the embedded vocabulary, never the system dictionary.
var testHuntDict = newHuntDict(wordvec.Words(), []string{"tain", "nair", "Proper"})

func TestHuntPuzzle(t *testing.T) {
	a, err := testHuntDict.puzzle(344)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := testHuntDict.puzzle(344)
	raw, _ := json.Marshal(a)
	again, _ := json.Marshal(b)
	if string(raw) != string(again) {
		t.Fatal("not deterministic")
	}
	g, ok := games.Lookup(wordhunt.Name)
	if !ok {
		t.Fatal("game not registered")
	}
	if err := g.Validate(raw); err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(a.Words)
	if len(words) < huntMinWords || len(words) > huntMaxWords {
		t.Fatalf("%d words", len(words))
	}
	if !slices.ContainsFunc(words, func(w string) bool { return len(w) >= huntLong }) {
		t.Fatal("no long word")
	}
}

func TestHuntSolve(t *testing.T) {
	var g wordhunt.Grid
	copy(g[:], "STANPRIDLANEKEYS")
	common, bonus := testHuntDict.solve(g)
	for _, w := range []string{"STAND", "PLAN", "TRAIN"} {
		if !slices.Contains(common, w) {
			t.Errorf("missing %s", w)
		}
	}
	if !slices.Contains(bonus, "NAIR") {
		t.Error("missing a rare word")
	}
}

func TestSplitHunt(t *testing.T) {
	common, other := splitHunt([]string{"plan", "colin", "robin"}, []string{"robin"}, map[string]bool{"colin": true, "robin": true})
	if !slices.Equal(common, []string{"plan"}) || !slices.Equal(other, []string{"robin"}) {
		t.Fatalf("%v %v", common, other)
	}
}

func TestHuntEndings(t *testing.T) {
	got := append(plurals("city"), inflections("plan")...)
	got = append(got, inflections("bake")...)
	// Nothing is built on a word that already has an ending.
	got = append(got, append(plurals("gets"), inflections("leader")...)...)
	want := []string{"cities", "planned", "planner", "planning", "baked", "baker", "baking"}
	if !slices.Equal(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestHuntCleanAndPlant(t *testing.T) {
	var g wordhunt.Grid
	copy(g[:], "STANPRIDLANEKEYS")
	if !clean(g) {
		t.Error("clean grid refused")
	}
	copy(g[:], "TIHSPRIDLANEKEYS") // a denied word, backwards
	if clean(g) {
		t.Error("offensive line accepted")
	}
	g = wordhunt.Grid{}
	if !plant(rand.New(rand.NewPCG(1, 2)), &g, "STANDING") {
		t.Fatal("could not plant")
	}
	for i := range g {
		if g[i] == 0 {
			g[i] = 'Z'
		}
	}
	if !g.Traceable("STANDING") {
		t.Fatal("planted word not on the grid")
	}
}
