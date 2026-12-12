// Package worksafe is the denylist that word content is checked against in
// tests. It catches the obvious; puzzles still need a human read.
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
