package wordvec

import (
	"slices"
	"testing"
)

func TestTable(t *testing.T) {
	words := Words()
	if len(words) != Len() || Len() < 20000 || Len() > 30000 {
		t.Fatalf("%d words", Len())
	}
	if len(data) > 3<<20 {
		t.Errorf("table is %d bytes", len(data))
	}
	for i, w := range words {
		if Blocked(w) {
			t.Errorf("blocked word %q in the vocabulary", w)
		}
		if r, ok := Rank(w); !ok || r != i {
			t.Fatalf("Rank(%q) = %d, %v", w, r, ok)
		}
	}
	if r, _ := Rank("the"); r != 0 {
		t.Errorf("not in frequency order: the is %d", r)
	}
	if Contains("zzzz") || Contains("The") {
		t.Error("contains a word it should not")
	}
	words[0] = "changed"
	if slices.Equal(words[:1], Words()[:1]) {
		t.Error("Words is not a copy")
	}
}

func TestSimilarity(t *testing.T) {
	sim := func(a, b string) float32 {
		i, ok := Rank(a)
		j, ok2 := Rank(b)
		if !ok || !ok2 {
			t.Fatalf("missing %s or %s", a, b)
		}
		return Similarity(i, j)
	}
	if s := sim("ocean", "ocean"); s < 0.999 || s > 1.001 {
		t.Errorf("self similarity %v", s)
	}
	if sim("ocean", "sea") <= sim("ocean", "lawyer") {
		t.Error("ocean is not closer to sea than to lawyer")
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	b, err := Encode([]string{"a", "b"}, [][]float32{{0.5, 0}, {0, -2}})
	if err != nil {
		t.Fatal(err)
	}
	tab, err := decode(string(b))
	if err != nil || tab.words[1] != "b" || tab.dot(0, 0) != 127*127 || tab.dot(0, 1) != 0 {
		t.Fatalf("%+v %v", tab, err)
	}
	if _, err := decode(string(b[:len(b)-1])); err == nil {
		t.Error("truncated table accepted")
	}
	if _, err := Encode([]string{"a"}, [][]float32{{0, 0}}); err == nil {
		t.Error("zero vector accepted")
	}
}
