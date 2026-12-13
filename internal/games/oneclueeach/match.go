package oneclueeach

import (
	"strings"
	"unicode"
)

// key is a word as it is compared: lower case letters and digits only.
func key(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// samePlural reports whether two keys are the same word, or a word and its
// simple plural.
func samePlural(a, b string) bool { return a == b || pluralOf(a, b) || pluralOf(b, a) }

// pluralOf reports whether p is a simple plural of s.
func pluralOf(p, s string) bool {
	if len(s) < 2 {
		return false
	}
	if p == s+"s" {
		return true
	}
	for _, end := range []string{"s", "x", "z", "ch", "sh", "o"} {
		if strings.HasSuffix(s, end) && p == s+"es" {
			return true
		}
	}
	return len(s) > 2 && strings.HasSuffix(s, "y") && p == s[:len(s)-1]+"ies"
}

// formOf reports whether a clue is the secret word or a plain form of it
// (plural, -ing, -ed, -er, -y), in either direction.
func formOf(clue, secret string) bool {
	return samePlural(clue, secret) || inflected(clue, secret) || inflected(secret, clue)
}

// inflected reports whether word is stem with a common ending.
func inflected(word, stem string) bool {
	if len(stem) < 3 {
		return false
	}
	last := stem[len(stem)-1:]
	bases := []string{stem, stem + last} // RUN, RUNN(ING)
	if last == "e" {
		bases = append(bases, stem[:len(stem)-1]) // BAK(ING)
	}
	for _, base := range bases {
		for _, end := range []string{"ing", "ings", "ed", "er", "ers", "y"} {
			if word == base+end {
				return true
			}
		}
	}
	return false
}
