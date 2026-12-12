package guesstheword

import "errors"

// Result is the score of one letter.
type Result string

// The three per-letter results, as sent over the wire.
const (
	Correct Result = "correct" // right letter, right spot
	Present Result = "present" // letter is in the word, but elsewhere
	Absent  Result = "absent"  // no (more) of that letter in the word
)

// Errors; test with errors.Is.
var (
	ErrInvalidGuess = errors.New("guesstheword: guess must be exactly five letters A-Z")
	ErrNotInList    = errors.New("guesstheword: guess is not in the word list")
	ErrBadPuzzle    = errors.New("guesstheword: puzzle answer is not five letters A-Z")
)

// NormalizeGuess uppercases an ASCII guess and checks it is exactly five
// letters A-Z. Anything else (wrong length, digits, spaces, non-ASCII bytes)
// returns ErrInvalidGuess.
func NormalizeGuess(s string) (string, error) {
	if len(s) != WordLength {
		return "", ErrInvalidGuess
	}
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		} else if c < 'A' || c > 'Z' {
			return "", ErrInvalidGuess
		}
	}
	return string(b), nil
}

// CheckGuess normalizes guess and requires it to be in the allowed list.
func CheckGuess(guess string) (string, error) {
	g, err := NormalizeGuess(guess)
	if err != nil {
		return "", err
	}
	if !IsAllowed(g) {
		return "", ErrNotInList
	}
	return g, nil
}

// Score compares guess with answer, both uppercase five-letter words, using
// the standard two-pass algorithm so repeated letters are counted correctly:
//
//  1. Mark every exact match Correct and remove that letter from the pool of
//     answer letters still available.
//  2. For each remaining guess letter, left to right, mark it Present if the
//     pool still holds that letter (and use one up), otherwise Absent.
//
// It does not check the word list; use CheckGuess first.
func Score(answer, guess string) [WordLength]Result {
	var res [WordLength]Result
	var pool [26]int
	for i := 0; i < WordLength; i++ {
		if guess[i] == answer[i] {
			res[i] = Correct
		} else {
			pool[answer[i]-'A']++
		}
	}
	for i := 0; i < WordLength; i++ {
		if res[i] == Correct {
			continue
		}
		if c := guess[i] - 'A'; pool[c] > 0 {
			pool[c]--
			res[i] = Present
		} else {
			res[i] = Absent
		}
	}
	return res
}

// Solved reports whether every letter is Correct.
func Solved(r [WordLength]Result) bool {
	for _, x := range r {
		if x != Correct {
			return false
		}
	}
	return true
}
