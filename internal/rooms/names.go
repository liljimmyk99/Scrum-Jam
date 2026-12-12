package rooms

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxNameLength = 20

// joiner is the zero width joiner, which holds emoji sequences together.
const joiner = '\u200d'

// maxMarks is the most combining marks kept on one character; more stack up
// over the lines around them.
const maxMarks = 3

// CleanText makes free text a player typed safe to keep and show to others:
// control, format, bidirectional and invisible characters are removed, spaces
// collapsed and piles of combining marks cut down. It returns ErrInvalidMove
// unless 1 to maxRunes characters with something visible among them are left.
// Every game must pass free-text answers through it (see the package doc). The
// result is still user content: write it with textContent only.
func CleanText(text string, maxRunes int) (string, error) {
	var b strings.Builder
	var prev rune // the last one kept
	marks, visible := 0, false
	for _, r := range text {
		switch {
		case unicode.IsSpace(r):
			r = ' '
		case r == joiner:
			// Invisible between letters and digits, so only kept after a
			// symbol or mark.
			if !unicode.IsSymbol(prev) && !unicode.IsMark(prev) {
				continue
			}
		case r == '\ufe0f': // emoji presentation
			if !unicode.IsSymbol(prev) && !unicode.IsDigit(prev) && prev != '#' && prev != '*' {
				continue
			}
		case !unicode.IsGraphic(r), r == utf8.RuneError, r == '\u2800', // blank braille
			unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector):
			continue
		}
		if unicode.IsMark(r) {
			if marks++; marks > maxMarks {
				continue
			}
		} else {
			marks = 0
		}
		visible = visible || unicode.In(r, unicode.L, unicode.N, unicode.P, unicode.S)
		b.WriteRune(r)
		prev = r
	}
	out := strings.Trim(strings.Join(strings.Fields(b.String()), " "), string(joiner)+" ")
	if n := utf8.RuneCountInString(out); !visible || n > maxRunes {
		return "", ErrInvalidMove
	}
	return out, nil
}

// cleanName is CleanText for a display name.
func cleanName(name string) (string, error) {
	name, err := CleanText(name, maxNameLength)
	if err != nil {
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
		out = strings.TrimRight(string(runes), string(joiner)+" ") + suffix
	}
	return out
}
