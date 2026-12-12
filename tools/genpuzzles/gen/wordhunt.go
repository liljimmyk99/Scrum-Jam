package gen

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordhunt"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordvec"
)

// Fixed PCG seed word for Word Hunt grids; leave it alone once puzzles have
// been published.
const huntSeed = 0x8f1d4c6a2b9e7035

// huntDictPath supplies the rarer words; only generating needs it.
const huntDictPath = "/usr/share/dict/web2"

const (
	huntMinWords = 40
	huntMaxWords = 120
	huntLong     = 7
	// Words past this place in the vocabulary are too unusual to be expected.
	huntCommonRank = 16000
	// Planted words are common ones of 7 to 9 letters.
	huntSeedRank  = 9000
	huntSeedMax   = 9
	huntMinVowels = 4
	huntMaxVowels = 7
	huntAttempts  = 5000
)

// Letters weighted roughly as in English text; Q is left out, as a lone Q tile
// is nearly unusable.
const huntLetters = "AAAAAAAABBCCCDDDDEEEEEEEEEEEFFGGGHHHIIIIIIIJKKLLLLLMMMNNNNNNOOOOOOOPPPRRRRRRSSSSSSSTTTTTTTUUUVVWWXYYYZ"

// huntNames are names and abbreviations in the vocabulary that the dictionary
// does not capitalise. They score, but are never shown as missed.
const huntNames = `
agha amar anil bader berri boro burt chao cline coli diller ecole erika goff
harman lina lori maier maris niles nils pais sloan tien`

type huntTrie struct {
	next        [26]*huntTrie
	word        string
	common, end bool
}

func (t *huntTrie) add(word string, common bool) {
	for i := 0; i < len(word); i++ {
		c := word[i] - 'A'
		if t.next[c] == nil {
			t.next[c] = &huntTrie{}
		}
		t = t.next[c]
	}
	t.word, t.end = word, true
	t.common = t.common || common
}

type huntDict struct {
	root  huntTrie
	seeds []string // long common words to plant in a grid
}

// newHuntDict builds the dictionary from lower-case common words (commonest
// first) and lower-case rarer words. The rarer words, and regular endings of
// both, are accepted as bonus words.
func newHuntDict(common, rare []string) *huntDict {
	d := &huntDict{}
	add := func(w string, isCommon bool) {
		if len(w) < wordhunt.MinLength || len(w) > wordhunt.Size*wordhunt.Size || !lowerAZ(w) || wordvec.Blocked(w) {
			return
		}
		d.root.add(strings.ToUpper(w), isCommon)
	}
	for i, w := range common {
		add(w, true)
		if i < huntSeedRank && len(w) >= huntLong && len(w) <= huntSeedMax && lowerAZ(w) && !wordvec.Blocked(w) {
			d.seeds = append(d.seeds, strings.ToUpper(w))
		}
		if len(w) >= 3 && !wordvec.Blocked(w) {
			for _, f := range append(plurals(w), inflections(w)...) {
				add(f, false)
			}
		}
	}
	for _, w := range rare {
		add(w, false)
		if len(w) >= 3 && !wordvec.Blocked(w) {
			for _, f := range plurals(w) {
				add(f, false)
			}
		}
	}
	return d
}

func lowerAZ(w string) bool {
	for i := 0; i < len(w); i++ {
		if w[i] < 'a' || w[i] > 'z' {
			return false
		}
	}
	return w != ""
}

func isVowel(c byte) bool { return strings.IndexByte("aeiouAEIOU", c) >= 0 }

func consonantY(w string) bool {
	return len(w) > 1 && w[len(w)-1] == 'y' && !isVowel(w[len(w)-2])
}

func plurals(w string) []string {
	switch {
	// Most words ending in one s are already plurals.
	case strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss"):
		return nil
	case consonantY(w):
		return []string{w[:len(w)-1] + "ies"}
	case strings.HasSuffix(w, "s"), strings.HasSuffix(w, "x"), strings.HasSuffix(w, "z"),
		strings.HasSuffix(w, "ch"), strings.HasSuffix(w, "sh"):
		return []string{w + "es"}
	}
	return []string{w + "s"}
}

// inflections are the regular -ed, -er and -ing forms.
func inflections(w string) []string {
	n := len(w)
	switch {
	case strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss"),
		strings.HasSuffix(w, "ed"), strings.HasSuffix(w, "er"), strings.HasSuffix(w, "ing"):
		return nil
	case consonantY(w):
		return []string{w[:n-1] + "ied", w[:n-1] + "ier", w + "ing"}
	case w[n-1] == 'e':
		return []string{w + "d", w + "r", w[:n-1] + "ing"}
	}
	// One vowel between consonants doubles the last letter: plan, planned.
	if !isVowel(w[n-1]) && !strings.ContainsRune("wxy", rune(w[n-1])) && isVowel(w[n-2]) && !isVowel(w[n-3]) && n <= 4 {
		w += w[n-1:]
	}
	return []string{w + "ed", w + "er", w + "ing"}
}

// solve returns the common and bonus words on the grid, each sorted.
func (d *huntDict) solve(g wordhunt.Grid) (common, bonus []string) {
	var used [len(g)]bool
	seen := map[*huntTrie]bool{}
	var walk func(cell int, t *huntTrie)
	walk = func(cell int, t *huntTrie) {
		t = t.next[g[cell]-'A']
		if t == nil {
			return
		}
		if t.end && !seen[t] {
			seen[t] = true
			if t.common {
				common = append(common, t.word)
			} else {
				bonus = append(bonus, t.word)
			}
		}
		used[cell] = true
		for next := range g {
			if !used[next] && wordhunt.Adjacent(cell, next) {
				walk(next, t)
			}
		}
		used[cell] = false
	}
	for cell := range g {
		walk(cell, &d.root)
	}
	slices.Sort(common)
	slices.Sort(bonus)
	return common, bonus
}

// plant writes word along a random path of touching cells.
func plant(r *rand.Rand, g *wordhunt.Grid, word string) bool {
	var walk func(cell, i int) bool
	walk = func(cell, i int) bool {
		g[cell] = word[i]
		if i == len(word)-1 {
			return true
		}
		for _, next := range r.Perm(len(g)) {
			if g[next] == 0 && wordhunt.Adjacent(cell, next) && walk(next, i+1) {
				return true
			}
		}
		g[cell] = 0
		return false
	}
	return walk(r.IntN(len(g)), 0)
}

// clean rejects grids that read as something offensive along a straight line,
// which is visible on a shared screen whether or not anyone links it.
func clean(g wordhunt.Grid) bool {
	const n = wordhunt.Size
	for start := range g {
		for _, step := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			line := []byte{}
			for r, c := start/n, start%n; r >= 0 && r < n && c >= 0 && c < n; r, c = r+step[0], c+step[1] {
				line = append(line, g[r*n+c])
				if len(line) >= 3 && wordvec.Blocked(string(line)) {
					return false
				}
			}
		}
	}
	return true
}

func (d *huntDict) puzzle(day int) (wordhunt.File, error) {
	if len(d.seeds) == 0 {
		return wordhunt.File{}, errors.New("word-hunt: no long words to plant")
	}
	r := rand.New(rand.NewPCG(huntSeed, uint64(int64(day))))
	for range huntAttempts {
		var g wordhunt.Grid
		if !plant(r, &g, d.seeds[r.IntN(len(d.seeds))]) {
			continue
		}
		vowels := 0
		for i := range g {
			if g[i] == 0 {
				g[i] = huntLetters[r.IntN(len(huntLetters))]
			}
			if isVowel(g[i]) {
				vowels++
			}
		}
		if vowels < huntMinVowels || vowels > huntMaxVowels || !clean(g) {
			continue
		}
		common, bonus := d.solve(g)
		size := 0
		for _, list := range [][]string{common, bonus} {
			for _, w := range list {
				size += wordhunt.FoundBytes(w)
			}
		}
		if len(common) < huntMinWords || len(common) > huntMaxWords || size > wordhunt.MaxFoundBytes {
			continue
		}
		f := wordhunt.File{Words: strings.Join(common, " "), Bonus: strings.Join(bonus, " ")}
		for row := range wordhunt.Size {
			f.Grid = append(f.Grid, string(g[row*wordhunt.Size:(row+1)*wordhunt.Size]))
		}
		return f, nil
	}
	return wordhunt.File{}, errors.New("word-hunt: no grid fits the limits")
}

var loadHuntDict = sync.OnceValues(func() (*huntDict, error) {
	f, err := os.Open(huntDictPath)
	if err != nil {
		return nil, fmt.Errorf("word-hunt: dictionary: %w", err)
	}
	defer f.Close()
	var rare []string
	names := map[string]bool{}
	for _, w := range strings.Fields(huntNames) {
		names[w] = true
	}
	// Lower-case entries are accepted; a capitalised one marks a likely name.
	for s := bufio.NewScanner(f); s.Scan(); {
		if w := s.Text(); lowerAZ(w) {
			rare = append(rare, w)
		} else {
			names[strings.ToLower(w)] = true
		}
	}
	common, other := splitHunt(wordvec.Words(), rare, names)
	return newHuntDict(common, append(other, rare...)), nil
})

// splitHunt picks the common words: those of the vocabulary that are frequent
// and not also names. The rest of the vocabulary is accepted as bonus words if
// the dictionary has it in lower case or it is no name.
func splitHunt(vocabulary, rare []string, names map[string]bool) (common, other []string) {
	lower := map[string]bool{}
	for _, w := range rare {
		lower[w] = true
	}
	for i, w := range vocabulary {
		switch {
		case i < huntCommonRank && !names[w]:
			common = append(common, w)
		case !names[w] || lower[w]:
			other = append(other, w)
		}
	}
	return common, other
}

// WordHunt makes a grid per day and lists every word on it.
type WordHunt struct{}

func init() { register(WordHunt{}) }

func (WordHunt) Name() string { return wordhunt.Name }

func (WordHunt) Puzzle(day int, _ time.Time) (any, error) {
	d, err := loadHuntDict()
	if err != nil {
		return nil, err
	}
	return d.puzzle(day)
}
