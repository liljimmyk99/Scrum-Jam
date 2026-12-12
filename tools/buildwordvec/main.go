// Command buildwordvec trims GloVe to the table embedded in
// internal/games/wordvec (see its README.md).
//
//	go run ./tools/buildwordvec -glove glove-wiki-gigaword-100.gz
package main

import (
	"bufio"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/wordvec"
)

var wordRE = regexp.MustCompile(`^[a-z]{2,15}$`)

// The only two-letter words kept; dictionaries list many abbreviations.
const shortWords = `am an as at ax be by do go he hi if in is it me my no of oh on or ox so to up us we`

// Common words the old dictionary lacks: recent ones and irregular forms.
const extraWords = `
airline airport app apps astronaut blog blogger browser cellphone chatbot database download
downloaded email emails freeway gadget homepage internet intranet laptop login logout malware
modem offline online paperwork password podcast selfie server skateboard smartphone snowboard
software startup spam spreadsheet texting touchscreen upload uploaded video videos webcam website
websites wifi workflow workspace
became began bent bled blew bought bound bred broke brought built burnt came caught chose clung
crept dealt did done drank drawn dreamt drew driven drove dug dwelt eaten fed feet fell felt flew
flown fled fought found froze frozen gave given gone got gotten grew grown had heard held hid hidden
hung kept knelt knew known laid lain led left lent lit lost made meant met mice men paid ran rang
ridden risen rode rose rung sang sank sat saw seen sent shone shook shot shown shrank slept slid
slung sold sought sped spent spoke spoken sprang spun stole stolen stood struck stuck stung sung
sunk swam swept swore sworn swum swung taken taught teeth thought threw thrown told took tore torn
understood went were wept woke woken won wore worn wound wove written wrote women children people
geese lice knives leaves lives loaves selves shelves thieves wives wolves halves
has does goes monday tuesday wednesday thursday friday saturday sunday mondays fridays saturdays sundays
january february april june july august september october november december
christmas halloween ramadan goodbye gentlemen
box boxes cafe cafes burger burgers cactus cookie cookies pasta yogurt okay rugby
backyard biotech biomedical biotechnology coastline countrywide crackdown cyber cyberspace
desktop electronically filmmaker filmmaking freelance freshwater fundraiser fundraising
gameplay groundbreaking handwritten headquarters healthcare macroeconomic mainland makeover
marketplace multimedia nightclub offline onboard outsourcing policymakers roadmap seafood
shoreline sitcom songwriter songwriting spacewalk spinoff spokesperson statewide superstar
timeline videotape weeklong weightlifting wheelchair workforce
crayon crayons firefighter firefighters igloo igloos pulley pulleys sandal sandals
toaster toasters zipper zippers backpack backpacks
`

func main() {
	glove := flag.String("glove", "", "GloVe vectors, word2vec text format, gzipped")
	dict := flag.String("dict", "/usr/share/dict/web2", "word list, one per line")
	out := flag.String("out", "internal/games/wordvec/vectors.bin", "output file")
	n := flag.Int("n", 25000, "number of words to keep")
	flag.Parse()
	if err := run(*glove, *dict, *out, *n); err != nil {
		fmt.Fprintln(os.Stderr, "buildwordvec:", err)
		os.Exit(1)
	}
}

func run(glove, dict, out string, n int) error {
	known, err := readDictionary(dict)
	if err != nil {
		return err
	}
	f, err := os.Open(glove)
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	words, vectors, err := trim(zr, known, n)
	if err != nil {
		return err
	}
	b, err := wordvec.Encode(words, vectors)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %d words, %d bytes to %s\n", len(words), len(b), out)
	return nil
}

// readDictionary returns the list's lower-case entries (capitalized ones are
// names) plus the extra words.
func readDictionary(path string) (map[string]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, w := range strings.Fields(string(b) + extraWords) {
		known[w] = true
	}
	return known, nil
}

// trim keeps the first n acceptable words; the input is in frequency order.
func trim(r io.Reader, known map[string]bool, n int) ([]string, [][]float32, error) {
	short := map[string]bool{}
	for _, w := range strings.Fields(shortWords) {
		short[w] = true
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	if !sc.Scan() {
		return nil, nil, errors.New("empty input")
	}
	var words []string
	var vectors [][]float32
	for len(words) < n && sc.Scan() {
		word, rest, _ := strings.Cut(sc.Text(), " ")
		if !wordRE.MatchString(word) || wordvec.Blocked(word) {
			continue
		}
		if len(word) == 2 && !short[word] || len(word) > 2 && !isWord(word, known) {
			continue
		}
		var v []float32
		for _, field := range strings.Fields(rest) {
			x, err := strconv.ParseFloat(field, 32)
			if err != nil {
				return nil, nil, err
			}
			v = append(v, float32(x))
		}
		words = append(words, word)
		vectors = append(vectors, v)
	}
	return words, vectors, sc.Err()
}

// isWord accepts dictionary words and their regular -s, -ed, -ing, -er and
// -est forms.
func isWord(w string, known map[string]bool) bool {
	if known[w] {
		return true
	}
	// stem reports whether w minus suffix, plus add, is a word.
	stem := func(suffix, add string) bool {
		s, ok := strings.CutSuffix(w, suffix)
		return ok && len(s) >= 2 && len(s)+len(add) >= 3 && known[s+add]
	}
	// doubled handles stopped, running.
	doubled := func(suffix string) bool {
		s, ok := strings.CutSuffix(w, suffix)
		l := len(s)
		return ok && l >= 4 && s[l-1] == s[l-2] && known[s[:l-1]]
	}
	return stem("s", "") || stem("es", "") || stem("ies", "y") ||
		stem("ed", "") || stem("d", "") && strings.HasSuffix(w, "ed") || stem("ied", "y") || doubled("ed") ||
		stem("ing", "") || stem("ing", "e") || doubled("ing") ||
		stem("er", "") || stem("r", "") && strings.HasSuffix(w, "er") || stem("ier", "y") || doubled("er") ||
		stem("est", "") || stem("st", "") && strings.HasSuffix(w, "est") || stem("iest", "y") || doubled("est")
}
