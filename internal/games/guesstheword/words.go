// Package guesstheword holds the rules for the Guess the Word game.
package guesstheword

import (
	_ "embed"
	"strings"
	"sync"
)

//go:embed wordlists/answers.txt
var answersRaw string

//go:embed wordlists/allowed.txt
var allowedRaw string

// WordLength is the number of letters in every word.
const WordLength = 5

var (
	once    sync.Once
	answers []string
	answerS map[string]struct{}
	allowS  map[string]struct{}
)

func parse(raw string) []string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func load() {
	once.Do(func() {
		answers = parse(answersRaw)
		answerS = make(map[string]struct{}, len(answers))
		for _, w := range answers {
			answerS[w] = struct{}{}
		}
		allowed := parse(allowedRaw)
		allowS = make(map[string]struct{}, len(allowed)+len(answers))
		for _, w := range allowed {
			allowS[w] = struct{}{}
		}
		// Answers are always valid guesses.
		for _, w := range answers {
			allowS[w] = struct{}{}
		}
	})
}

// validShape reports whether word is exactly five letters A-Z.
func validShape(word string) bool {
	if len(word) != WordLength {
		return false
	}
	for i := 0; i < len(word); i++ {
		if word[i] < 'A' || word[i] > 'Z' {
			return false
		}
	}
	return true
}

// Answers returns a copy of the answer list (sorted, uppercase).
func Answers() []string {
	load()
	return append([]string(nil), answers...)
}

// IsAllowed reports whether word is an accepted guess. word must be
// uppercase A-Z and exactly five letters; anything else returns false.
func IsAllowed(word string) bool {
	if !validShape(word) {
		return false
	}
	load()
	_, ok := allowS[word]
	return ok
}

// IsAnswer reports whether word is in the answer list. Same input rules as
// IsAllowed.
func IsAnswer(word string) bool {
	if !validShape(word) {
		return false
	}
	load()
	_, ok := answerS[word]
	return ok
}
