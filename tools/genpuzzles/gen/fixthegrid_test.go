package gen

import (
	"encoding/json"
	"testing"
)

func TestFixTheGridDeterministic(t *testing.T) {
	var out [2]string
	for i := range out {
		p, err := FixTheGrid{}.Puzzle(344, d("2026-12-11"))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(p)
		out[i] = string(b)
	}
	if out[0] != out[1] {
		t.Fatalf("%s != %s", out[0], out[1])
	}
}
