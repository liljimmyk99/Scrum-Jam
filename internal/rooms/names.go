package rooms

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxNameLength = 20

// cleanName removes control, format and bidirectional characters (keeping the
// zero width joiner that emoji use), collapses spaces and checks the length.
func cleanName(name string) (string, error) {
	const joiner = '‍'
	name = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case r != joiner && unicode.In(r, unicode.Cc, unicode.Cf, unicode.Co, unicode.Bidi_Control):
			return -1
		}
		return r
	}, strings.ToValidUTF8(name, ""))
	name = strings.Trim(strings.Join(strings.Fields(name), " "), string(joiner)+" ")
	if n := utf8.RuneCountInString(name); n < 1 || n > maxNameLength {
		return "", ErrInvalidName
	}
	return name, nil
}

// uniqueName adds " 2", " 3"... until taken is false, shortening name to stay
// within the length limit.
func uniqueName(name string, taken func(string) bool) string {
	out := name
	for i := 2; taken(out); i++ {
		suffix := " " + strconv.Itoa(i)
		runes := []rune(name)
		if keep := maxNameLength - len(suffix); len(runes) > keep {
			runes = runes[:keep]
		}
		out = strings.TrimSpace(string(runes)) + suffix
	}
	return out
}
