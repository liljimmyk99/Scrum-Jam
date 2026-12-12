package rooms

import (
	"encoding/base64"
	"io"
	"strings"
)

// codeAlphabet has no look-alikes (I, L, O, 0, 1).
const (
	codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	codeLength   = 6
	tokenBytes   = 16
)

// newCode draws a room code from r, without modulo bias.
func newCode(r io.Reader) (string, error) {
	const limit = 256 - 256%len(codeAlphabet)
	var b strings.Builder
	var one [1]byte
	for b.Len() < codeLength {
		if _, err := io.ReadFull(r, one[:]); err != nil {
			return "", err
		}
		if int(one[0]) < limit {
			b.WriteByte(codeAlphabet[int(one[0])%len(codeAlphabet)])
		}
	}
	return b.String(), nil
}

// newToken draws a seat token from r.
func newToken(r io.Reader) (string, error) {
	b := make([]byte, tokenBytes)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
