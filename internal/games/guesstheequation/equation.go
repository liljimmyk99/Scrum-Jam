package guesstheequation

import "strings"

// Length is the number of characters in every puzzle and guess.
const Length = 8

// Check reports whether s is a true equation: Length characters from
// 0-9 + - * / =, a calculation with at least one operator on the left of a
// single "=" and one plain number on the right. * and / bind tighter than
// + and -, and each level is read left to right. Numbers have no leading
// zeros and no sign. Dividing by zero is invalid. The arithmetic is exact
// (fractions), so 7/2*4=14 is true and nothing is ever rounded.
func Check(s string) bool {
	if len(s) != Length || !wellFormed(s) {
		return false
	}
	lhs, rhs, found := strings.Cut(s, "=")
	if !found {
		return false
	}
	want, rest, ok := number(rhs)
	if !ok || rest != "" {
		return false
	}
	got, ok := evaluate(lhs)
	return ok && got.num == want*got.den
}

// wellFormed reports whether every byte is one a guess may contain.
func wellFormed(s string) bool {
	for i := 0; i < len(s); i++ {
		if !strings.ContainsRune("0123456789+-*/=", rune(s[i])) {
			return false
		}
	}
	return true
}

// fraction is an exact value; den is never zero but may be negative. With at
// most Length characters the parts stay far inside int64.
type fraction struct{ num, den int64 }

// number reads a leading number with no leading zero.
func number(s string) (n int64, rest string, ok bool) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int64(s[i]-'0')
		i++
	}
	if i == 0 || (i > 1 && s[0] == '0') {
		return 0, "", false
	}
	return n, s[i:], true
}

// term reads a run of numbers joined by * and /.
func term(s string) (v fraction, rest string, ops int, ok bool) {
	n, rest, ok := number(s)
	if !ok {
		return v, "", 0, false
	}
	v = fraction{n, 1}
	for rest != "" && (rest[0] == '*' || rest[0] == '/') {
		op := rest[0]
		if n, rest, ok = number(rest[1:]); !ok {
			return v, "", 0, false
		}
		if op == '*' {
			v.num *= n
		} else if n == 0 {
			return v, "", 0, false
		} else {
			v.den *= n
		}
		ops++
	}
	return v, rest, ops, true
}

// evaluate computes a left-hand side that has at least one operator.
func evaluate(s string) (fraction, bool) {
	total, rest, ops, ok := term(s)
	for ok && rest != "" {
		op := rest[0]
		if op != '+' && op != '-' {
			return total, false
		}
		var v fraction
		var more int
		v, rest, more, ok = term(rest[1:])
		if !ok {
			break
		}
		if op == '-' {
			v.num = -v.num
		}
		total = fraction{total.num*v.den + v.num*total.den, total.den * v.den}
		ops += more + 1
	}
	return total, ok && ops > 0
}
