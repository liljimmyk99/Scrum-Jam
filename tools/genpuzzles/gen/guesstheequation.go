package gen

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheequation"
)

// Fixed PCG seed words for the Guess the Equation shuffle. Changing them, the
// filter or the enumeration order changes every future puzzle.
const (
	equationSeed1 = 0x7a1d4c9e2b8f6053
	equationSeed2 = 0x3c6ef372fe94f82b
)

// The kinds of answer. Days rotate through them so the year stays varied.
const (
	eqMixed = iota // two operators, at least one of * /
	eqTimes        // a single * or /
	eqPlus         // only + and -
	eqKinds
)

// GuessTheEquation picks daily answers from every interesting equation of the
// game's length. Each kind is shuffled once; a day takes the next unused one
// of its kind, so nothing repeats until a kind runs out.
type GuessTheEquation struct{}

func init() { register(GuessTheEquation{}) }

// Name implements Game.
func (GuessTheEquation) Name() string { return guesstheequation.Name }

// Puzzle implements Game.
func (GuessTheEquation) Puzzle(day int, _ time.Time) (any, error) {
	// Four days: mixed, times, mixed, plus.
	q, r := day/4, day%4
	if r < 0 {
		q, r = q-1, r+4
	}
	kind, n := eqMixed, 2*q+r/2
	switch r {
	case 1:
		kind, n = eqTimes, q
	case 3:
		kind, n = eqPlus, q
	}
	pool := equationPools()[kind]
	return struct {
		Equation string `json:"equation"`
	}{pool[((n%len(pool))+len(pool))%len(pool)]}, nil
}

// equationPools builds the shuffled answer lists. Within a list no two
// equations use the same characters, so 12+35=47 rules out 35+12=47.
var equationPools = sync.OnceValue(func() [eqKinds][]string {
	var all [eqKinds][]string
	var nums []int
	var ops []byte
	// build extends a left-hand side that has used `used` characters.
	var build func(lhs string, used int)
	build = func(lhs string, used int) {
		if len(ops) > 0 {
			if s, kind, ok := interesting(lhs, nums, ops); ok {
				all[kind] = append(all[kind], s)
			}
		}
		// Room for an operator, a digit, "=" and a result.
		if len(ops) == 2 || used+4 > guesstheequation.Length {
			return
		}
		for _, op := range []byte("+-*/") {
			ops = append(ops, op)
			operands(guesstheequation.Length-used-3, func(n int, s string) {
				nums = append(nums, n)
				build(lhs+string(op)+s, used+1+len(s))
				nums = nums[:len(nums)-1]
			})
			ops = ops[:len(ops)-1]
		}
	}
	operands(guesstheequation.Length-4, func(n int, s string) {
		nums = append(nums[:0], n)
		build(s, len(s))
	})

	r := rand.New(rand.NewPCG(equationSeed1, equationSeed2))
	for k := range all {
		r.Shuffle(len(all[k]), func(i, j int) { all[k][i], all[k][j] = all[k][j], all[k][i] })
		seen := map[string]bool{}
		all[k] = slices.DeleteFunc(all[k], func(s string) bool {
			b := []byte(s)
			slices.Sort(b)
			dup := seen[string(b)]
			seen[string(b)] = true
			return dup
		})
	}
	return all
})

// operands calls f for every positive number of at most width digits.
func operands(width int, f func(n int, s string)) {
	limit := 1
	for range width {
		limit *= 10
	}
	for n := 1; n < limit; n++ {
		f(n, strconv.Itoa(n))
	}
}

// interesting completes lhs into an answer of the right length, or rejects it:
// no times or divide by 1, divisions come out whole and are not x/x, nothing
// is undone later (+7-7, *7/7), and the running total stays above zero. Zero
// is never an operand (operands starts at 1).
func interesting(lhs string, nums []int, ops []byte) (string, int, bool) {
	var plus, minus []int // values of the added and subtracted terms
	var times, over []int // factors and divisors of the current term
	value, sign, total := nums[0], 1, 0
	times = append(times, nums[0])
	closeTerm := func() bool {
		for _, d := range over {
			if slices.Contains(times, d) {
				return false
			}
		}
		if sign > 0 {
			plus = append(plus, value)
		} else {
			minus = append(minus, value)
		}
		total += sign * value
		return total > 0
	}
	scaled := false
	for i, op := range ops {
		n := nums[i+1]
		switch op {
		case '*', '/':
			scaled = true
			if n == 1 || (i == 0 || ops[i-1] == '+' || ops[i-1] == '-') && nums[i] == 1 {
				return "", 0, false
			}
			if op == '*' {
				value *= n
				times = append(times, n)
				continue
			}
			if value%n != 0 || value == n {
				return "", 0, false
			}
			value /= n
			over = append(over, n)
		default:
			if !closeTerm() {
				return "", 0, false
			}
			sign, value = 1, n
			if op == '-' {
				sign = -1
			}
			times, over = append(times[:0], n), over[:0]
		}
	}
	if !closeTerm() {
		return "", 0, false
	}
	for _, v := range minus {
		if slices.Contains(plus, v) {
			return "", 0, false
		}
	}
	var b strings.Builder
	b.WriteString(lhs)
	b.WriteByte('=')
	b.WriteString(strconv.Itoa(total))
	if b.Len() != guesstheequation.Length {
		return "", 0, false
	}
	switch {
	case !scaled:
		return b.String(), eqPlus, true
	case len(ops) == 1:
		return b.String(), eqTimes, true
	}
	return b.String(), eqMixed, true
}
