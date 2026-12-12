package guesstheword

import (
	"sort"
	"strings"
	"testing"
)

func checkList(t *testing.T, name, raw string) []string {
	t.Helper()
	if !strings.HasSuffix(raw, "\n") || strings.Contains(raw, "\r") {
		t.Fatalf("%s: must use \\n line endings and end with a newline", name)
	}
	lines := strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
	for i, w := range lines {
		if !validShape(w) {
			t.Fatalf("%s line %d: %q is not exactly 5 letters A-Z", name, i+1, w)
		}
		if i > 0 && lines[i-1] >= w {
			t.Fatalf("%s line %d: %q not sorted or duplicate (after %q)", name, i+1, w, lines[i-1])
		}
	}
	if !sort.StringsAreSorted(lines) {
		t.Fatalf("%s: not sorted", name)
	}
	return lines
}

func TestListsWellFormed(t *testing.T) {
	ans := checkList(t, "answers.txt", answersRaw)
	allowed := checkList(t, "allowed.txt", allowedRaw)
	if len(ans) < 1000 {
		t.Fatalf("answers: got %d, want >= 1000", len(ans))
	}
	set := make(map[string]bool, len(allowed))
	for _, w := range allowed {
		set[w] = true
	}
	for _, w := range ans {
		if !set[w] {
			t.Errorf("answer %q missing from allowed", w)
		}
	}
	if len(allowed) < len(ans) {
		t.Errorf("allowed (%d) smaller than answers (%d)", len(allowed), len(ans))
	}
}

func TestAnswersDenylist(t *testing.T) {
	deny := []string{
		"SLUTS", "WHORE", "NAZIS", "RAPED", "PORNO", "NIGGA", "FAGOT", "COCKS",
		"DILDO", "PENIS", "BITCH", "SHITS", "DAMNS", "BOOBS",
	}
	for _, w := range deny {
		if IsAnswer(w) {
			t.Errorf("denylisted word %q is an answer", w)
		}
	}
}

func TestKnownWords(t *testing.T) {
	for _, w := range []string{"MERGE", "EAGLE", "LLAMA", "SPEED", "EMAIL", "PIZZA"} {
		if !IsAnswer(w) {
			t.Errorf("%s should be an answer", w)
		}
		if !IsAllowed(w) {
			t.Errorf("%s should be allowed", w)
		}
	}
	// Obscure but valid guess, not an answer.
	if IsAnswer("AALII") || !IsAllowed("AALII") {
		t.Errorf("AALII should be allowed but not an answer")
	}
}

func TestIsAllowedRejectsBadInput(t *testing.T) {
	for _, w := range []string{"AB", "abcde", "ABCD1", "", "ABCDEF", "MERGE ", "merge"} {
		if IsAllowed(w) {
			t.Errorf("IsAllowed(%q) = true, want false", w)
		}
		if IsAnswer(w) {
			t.Errorf("IsAnswer(%q) = true, want false", w)
		}
	}
}

func TestAnswersReturnsCopy(t *testing.T) {
	a := Answers()
	first := a[0]
	a[0] = "ZZZZZ"
	if Answers()[0] != first {
		t.Fatal("Answers() exposes internal slice")
	}
}
