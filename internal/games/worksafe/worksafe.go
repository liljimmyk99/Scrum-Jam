// Package worksafe is the denylist that word content is checked against in
// tests and by the puzzle authoring API. It catches the obvious; puzzles
// still need a human read.
package worksafe

import "strings"

var deny = []string{
	"SLUT", "SLUTS", "WHORE", "NAZI", "NAZIS", "RAPE", "RAPED", "PORN", "PORNO", "NIGGA", "NIGGER", "FAG", "FAGOT",
	"COCK", "COCKS", "DILDO", "PENIS", "BITCH", "SHIT", "SHITS", "DAMN", "DAMNS", "BOOBS", "FUCK", "CUNT", "ASSHOLE",
}

var denySet = func() map[string]bool {
	m := make(map[string]bool, len(deny))
	for _, w := range deny {
		m[w] = true
	}
	return m
}()

// Denied reports whether word (any case) is on the list.
func Denied(word string) bool { return denySet[strings.ToUpper(strings.TrimSpace(word))] }

// Words returns the list.
func Words() []string { return append([]string(nil), deny...) }

// TextDenied reports whether any run of ASCII letters in s (any case) is on
// the list, so "Red flag: SLUT!" is caught but "CONSULTANT" is not.
func TextDenied(s string) bool {
	words := strings.FieldsFunc(s, func(r rune) bool {
		return (r < 'A' || r > 'Z') && (r < 'a' || r > 'z')
	})
	for _, w := range words {
		if Denied(w) {
			return true
		}
	}
	return false
}
