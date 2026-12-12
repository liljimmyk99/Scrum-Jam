// Package wordvec is a trimmed table of common English words with a small
// meaning vector for each, built from GloVe by tools/buildwordvec (README.md).
//
// Words are kept in frequency order, commonest first, so the same list serves
// as a "common word" filter. The table is embedded and decoded on first use;
// the vectors are read straight from the embedded bytes, not copied.
package wordvec

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"math"
	"slices"
	"strings"
	"sync"
)

// vectors.bin layout (integers little-endian uint32): magic, word count,
// dimensions, length of the word block, the words joined by newlines, then
// count*dimensions signed bytes, one vector after another.
const (
	magic      = "WV01"
	headerSize = 16
)

//go:embed vectors.bin
var data string

type table struct {
	words []string
	index map[string]int
	dim   int
	vecs  string    // count*dim int8 values
	inv   []float32 // 1/length of each vector
}

var errBad = errors.New("wordvec: bad table")

var load = sync.OnceValue(func() *table {
	t, err := decode(data)
	if err != nil {
		panic(err) // the embedded table is checked by the tests
	}
	return t
})

func decode(s string) (*table, error) {
	if len(s) < headerSize || s[:4] != magic {
		return nil, errBad
	}
	u32 := func(at int) int { return int(binary.LittleEndian.Uint32([]byte(s[at : at+4]))) }
	n, dim, size := u32(4), u32(8), u32(12)
	if n < 1 || dim < 1 || size < 1 || len(s) != headerSize+size+n*dim {
		return nil, errBad
	}
	t := &table{
		words: strings.Split(s[headerSize:headerSize+size], "\n"),
		index: make(map[string]int, n),
		dim:   dim,
		vecs:  s[headerSize+size:],
		inv:   make([]float32, n),
	}
	if len(t.words) != n {
		return nil, errBad
	}
	for i, w := range t.words {
		t.index[w] = i
		d := t.dot(i, i)
		if d == 0 {
			return nil, errBad
		}
		t.inv[i] = float32(1 / math.Sqrt(float64(d)))
	}
	if len(t.index) != n {
		return nil, errBad
	}
	return t, nil
}

func (t *table) dot(i, j int) int32 {
	a, b := t.vecs[i*t.dim:(i+1)*t.dim], t.vecs[j*t.dim:(j+1)*t.dim]
	b = b[:len(a)]
	var sum int32
	for k := 0; k < len(a); k++ {
		sum += int32(int8(a[k])) * int32(int8(b[k]))
	}
	return sum
}

// Len is the number of words.
func Len() int { return len(load().words) }

// Words returns a copy of the vocabulary, commonest first.
func Words() []string { return slices.Clone(load().words) }

// Rank returns a word's place in the frequency order (0 is the commonest).
// Words are lower case.
func Rank(word string) (int, bool) {
	i, ok := load().index[word]
	return i, ok
}

// Contains reports whether the lower-case word is in the vocabulary.
func Contains(word string) bool {
	_, ok := Rank(word)
	return ok
}

// Similarity is the cosine similarity of the words at two ranks, from -1 to 1.
// Both must be in [0, Len()).
func Similarity(i, j int) float32 {
	t := load()
	return float32(t.dot(i, j)) * t.inv[i] * t.inv[j]
}

// Encode builds a table from words in frequency order and their vectors. Each
// vector is scaled so its largest component fills a signed byte; only its
// direction matters. tools/buildwordvec uses it.
func Encode(words []string, vectors [][]float32) ([]byte, error) {
	if len(words) == 0 || len(words) != len(vectors) || len(vectors[0]) == 0 {
		return nil, errBad
	}
	dim := len(vectors[0])
	block := strings.Join(words, "\n")
	out := []byte(magic)
	for _, v := range []int{len(words), dim, len(block)} {
		out = binary.LittleEndian.AppendUint32(out, uint32(v))
	}
	out = append(out, block...)
	for _, v := range vectors {
		var peak float64
		for _, x := range v {
			peak = max(peak, math.Abs(float64(x)))
		}
		if len(v) != dim || peak == 0 {
			return nil, errBad
		}
		for _, x := range v {
			out = append(out, byte(int8(math.Round(float64(x)/peak*127))))
		}
	}
	return out, nil
}
