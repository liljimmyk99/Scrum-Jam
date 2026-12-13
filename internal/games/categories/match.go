package categories

import (
	"slices"
	"strings"
	"unicode"
)

// words is an answer lowercased without a leading article, the form both the
// letter rule and matching look at.
func words(answer string) string {
	s := strings.ToLower(strings.TrimSpace(answer))
	s = strings.TrimLeftFunc(s, notAlnum)
	for _, article := range []string{"a ", "an ", "the "} {
		if rest, ok := strings.CutPrefix(s, article); ok && strings.IndexFunc(rest, isAlnum) >= 0 {
			return strings.TrimLeftFunc(rest, notAlnum)
		}
	}
	return s
}

func isAlnum(r rune) bool  { return unicode.IsLetter(r) || unicode.IsNumber(r) }
func notAlnum(r rune) bool { return !isAlnum(r) }

// startsWith reports whether the answer begins with the round's letter. A
// leading article does not count.
func startsWith(answer, letter string) bool {
	return strings.HasPrefix(words(answer), strings.ToLower(letter))
}

// matchKey drops everything matching ignores: case, a leading article, spaces
// and punctuation.
func matchKey(answer string) string {
	return strings.Map(func(r rune) rune {
		if isAlnum(r) || unicode.IsMark(r) {
			return r
		}
		return -1
	}, words(answer))
}

// plural reports whether many is a simple plural of one.
func plural(one, many string) bool {
	if many == one+"s" {
		return true
	}
	if slices.ContainsFunc([]string{"s", "x", "z", "ch", "sh", "o"}, func(end string) bool {
		return strings.HasSuffix(one, end)
	}) && many == one+"es" {
		return true
	}
	stem, ok := strings.CutSuffix(one, "y")
	return ok && many == stem+"ies"
}

// same reports whether two match keys are the same answer.
func same(a, b string) bool { return a == b || plural(a, b) || plural(b, a) }
