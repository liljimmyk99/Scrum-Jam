// Package minicrossword holds the rules for the Mini Crossword: a 5x5
// crossword the server checks on request.
//
// A puzzle file is the solution, row by row with "#" for black squares, and a
// clue for every entry, keyed by its number:
//
//	{"rows":["#HUSH","VILLA",...],"across":{"1":"..."},"down":{"1":"..."}}
//
// Squares are numbered as in any crossword, left to right and top to bottom.
package minicrossword

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

// Name is the slug.
const Name = "mini-crossword"

const (
	size    = 5
	black   = '#'
	empty   = '.' // an open square with no letter, in a move
	maxClue = 120
)

// Move rejection code (besides games.CodeBadMove).
const codeInvalidGrid = "invalid_grid"

const (
	statusPlaying = "playing"
	statusSolved  = "solved"
	statusGivenUp = "given_up"
)

var (
	rowRE  = regexp.MustCompile(`^[A-Z#]{5}$`)
	errBad = errors.New("minicrossword: bad puzzle file")
)

type file struct {
	Rows   []string          `json:"rows"`
	Across map[string]string `json:"across"`
	Down   map[string]string `json:"down"`
}

// entry is one answer in the grid. It carries no letters.
type entry struct {
	Num  int    `json:"num"`
	Row  int    `json:"row"`
	Col  int    `json:"col"`
	Len  int    `json:"len"`
	Clue string `json:"clue"`
}

type puzzle struct {
	rows         []string
	across, down []entry
}

func parse(raw json.RawMessage) (puzzle, error) {
	var f file
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Rows) != size {
		return puzzle{}, errBad
	}
	for _, row := range f.Rows {
		if !rowRE.MatchString(row) {
			return puzzle{}, errBad
		}
	}
	p := puzzle{rows: f.Rows}
	open := func(r, c int) bool { return r >= 0 && r < size && c >= 0 && c < size && f.Rows[r][c] != black }
	length := func(r, c, dr, dc int) int {
		n := 0
		for open(r+n*dr, c+n*dc) {
			n++
		}
		return n
	}
	num := 0
	for r := range size {
		for c := range size {
			if !open(r, c) {
				continue
			}
			a := !open(r, c-1) && open(r, c+1)
			d := !open(r-1, c) && open(r+1, c)
			// A square with no neighbor at all could never be clued.
			if !open(r, c-1) && !open(r, c+1) && !open(r-1, c) && !open(r+1, c) {
				return puzzle{}, errBad
			}
			if !a && !d {
				continue
			}
			num++
			if a {
				p.across = append(p.across, entry{num, r, c, length(r, c, 0, 1), f.Across[strconv.Itoa(num)]})
			}
			if d {
				p.down = append(p.down, entry{num, r, c, length(r, c, 1, 0), f.Down[strconv.Itoa(num)]})
			}
		}
	}
	// Every entry has a clue and every clue has an entry.
	if len(p.across) == 0 || len(p.down) == 0 || len(f.Across) != len(p.across) || len(f.Down) != len(p.down) {
		return puzzle{}, errBad
	}
	for _, list := range [][]entry{p.across, p.down} {
		for _, e := range list {
			if strings.TrimSpace(e.Clue) == "" || len(e.Clue) > maxClue {
				return puzzle{}, errBad
			}
		}
	}
	return p, nil
}

// pattern is the grid without its letters.
func (p puzzle) pattern() []string {
	out := make([]string, size)
	for r, row := range p.rows {
		out[r] = strings.Map(func(ch rune) rune {
			if ch == black {
				return black
			}
			return empty
		}, row)
	}
	return out
}

type info struct {
	Rows   []string `json:"rows"` // "#" black, "." open
	Across []entry  `json:"across"`
	Down   []entry  `json:"down"`
}

type move struct {
	// Grid is the player's rows: A-Z, "." for an empty square, "#" for black.
	Grid   []string `json:"grid"`
	GiveUp bool     `json:"giveUp"`
}

// solvedEntries are the numbers of the entries filled in correctly.
type solvedEntries struct {
	Across []int `json:"across"`
	Down   []int `json:"down"`
}

type reply struct {
	Status   string        `json:"status"` // playing, solved, given_up
	Wrong    []int         `json:"wrong"`  // filled squares that are wrong, as row*5+col
	Solved   solvedEntries `json:"solved"`
	Solution []string      `json:"solution,omitempty"` // once the game is over
}

type game struct{}

func init() { games.Register(game{}) }

func (game) Name() string  { return Name }
func (game) Title() string { return "Mini Crossword" }
func (game) Blurb() string { return "A small crossword. Split the across and down clues." }

func (game) Validate(raw json.RawMessage) error {
	_, err := parse(raw)
	return err
}

// Words returns every across and down entry, for the authoring checks.
func (game) Words(raw json.RawMessage) ([]string, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range p.across {
		out = append(out, p.rows[e.Row][e.Col:e.Col+e.Len])
	}
	for _, e := range p.down {
		b := make([]byte, e.Len)
		for i := range b {
			b[i] = p.rows[e.Row+i][e.Col]
		}
		out = append(out, string(b))
	}
	return out, nil
}

func (game) Info(raw json.RawMessage) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return info{Rows: p.pattern(), Across: p.across, Down: p.down}, nil
}

// Move checks the grid sent. It needs no history: how many checks a player
// made is counted by the browser.
func (game) Move(raw json.RawMessage, body []byte) (any, error) {
	p, err := parse(raw)
	if err != nil {
		return nil, err
	}
	var m move
	if err := games.Decode(body, &m); err != nil {
		return nil, err
	}
	if !p.fits(m.Grid) {
		return nil, games.Reject(codeInvalidGrid)
	}
	out := reply{Status: statusSolved, Wrong: []int{}, Solved: solvedEntries{Across: []int{}, Down: []int{}}}
	for r, row := range p.rows {
		for c := range size {
			got := m.Grid[r][c]
			if got == row[c] {
				continue
			}
			out.Status = statusPlaying
			if got != empty {
				out.Wrong = append(out.Wrong, r*size+c)
			}
		}
	}
	for _, e := range p.across {
		if m.Grid[e.Row][e.Col:e.Col+e.Len] == p.rows[e.Row][e.Col:e.Col+e.Len] {
			out.Solved.Across = append(out.Solved.Across, e.Num)
		}
	}
	for _, e := range p.down {
		right := true
		for r := e.Row; r < e.Row+e.Len; r++ {
			right = right && m.Grid[r][e.Col] == p.rows[r][e.Col]
		}
		if right {
			out.Solved.Down = append(out.Solved.Down, e.Num)
		}
	}
	if out.Status != statusSolved && m.GiveUp {
		out.Status = statusGivenUp
	}
	if out.Status != statusPlaying {
		out.Solution = p.rows
	}
	return out, nil
}

// fits reports whether grid has the puzzle's shape and only letters or "." in
// its open squares.
func (p puzzle) fits(grid []string) bool {
	if len(grid) != size {
		return false
	}
	for r, row := range grid {
		if len(row) != size {
			return false
		}
		for c := range size {
			ch := row[c]
			if p.rows[r][c] == black {
				if ch != black {
					return false
				}
			} else if ch != empty && (ch < 'A' || ch > 'Z') {
				return false
			}
		}
	}
	return true
}
