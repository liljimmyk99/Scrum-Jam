package worksafe

import "testing"

func TestTextDenied(t *testing.T) {
	for s, want := range map[string]bool{
		"":                      false,
		"CONSULTANT":            false,
		"Red flag: slut!":       true,
		"[a word=SHIT|DARN]":    true,
		"Pass the salt, please": false,
		"NAZI's":                true,
	} {
		if got := TextDenied(s); got != want {
			t.Errorf("TextDenied(%q) = %v", s, got)
		}
	}
}
