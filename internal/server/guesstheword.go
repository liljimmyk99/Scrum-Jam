package server

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/internal/ratelimit"
)

// maxGuessBody caps a guess request body.
const maxGuessBody = 1 << 10

// Machine-readable error codes in {"error": ...}.
const (
	errBadDate     = "invalid_date"
	errNotFound    = "not_found"
	errMethod      = "method_not_allowed"
	errMediaType   = "unsupported_media_type"
	errTooLarge    = "body_too_large"
	errBadJSON     = "invalid_json"
	errBadGuess    = "invalid_guess"
	errNotInList   = "not_in_word_list"
	errBadAttempt  = "invalid_attempt"
	errBadResult   = "invalid_result"
	errRateLimited = "rate_limited"
	errInternal    = "internal_error"
)

type guessRequest struct {
	Guess   string `json:"guess"`
	Attempt *int   `json:"attempt"`
}

type guessResponse struct {
	Result []guesstheword.Result `json:"result"`
	Solved bool                  `json:"solved"`
	Answer string                `json:"answer,omitempty"`
}

type infoResponse struct {
	Date        string `json:"date"`
	Length      int    `json:"length"`
	MaxAttempts int    `json:"maxAttempts"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func (s *Server) registerGuessTheWord(mux *http.ServeMux) {
	if s.puzzles == nil {
		return
	}
	base := "/api/" + guesstheword.Game + "/{date}"
	mux.HandleFunc(base, s.limited(http.MethodGet, s.handleInfo))
	mux.HandleFunc(base+"/guess", s.limited(http.MethodPost, s.handleGuess))
}

// clientIP is the rate-limit key for the client. It is the TCP peer address,
// except that with trustCloudflare and a peer that is cloudflared (proxy, or
// any loopback address if proxy is unset) it is the one valid CF-Connecting-IP
// value. No other forwarding header
// is trusted (see docs/security.md). IPv6 clients are keyed by their /64,
// since one client usually holds a whole /64.
func clientIP(r *http.Request, trustCloudflare bool, proxy netip.Addr) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	from := peer.Unmap()
	fromProxy := from == proxy || (!proxy.IsValid() && from.IsLoopback())
	if trustCloudflare && fromProxy {
		if v := r.Header.Values("CF-Connecting-IP"); len(v) == 1 {
			if addr, err := netip.ParseAddr(v[0]); err == nil && addr.Zone() == "" {
				return rateKey(addr)
			}
		}
	}
	return rateKey(peer)
}

// rateKey is addr itself for IPv4 (including IPv4-mapped IPv6), and the /64
// prefix for IPv6.
func rateKey(addr netip.Addr) string {
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	// Prefix drops any zone; it cannot fail for 64 bits of an IPv6 address.
	p, _ := addr.Prefix(64)
	return p.String()
}

// limited wraps h with the game APIs' rate limit and a method check.
func (s *Server) limited(method string, h http.HandlerFunc) http.HandlerFunc {
	return s.limitedBy(s.limiter, method, h)
}

// limitedBy wraps h with l's per-IP rate limit and a method check, both
// answering in JSON.
func (s *Server) limitedBy(l *ratelimit.Limiter, method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ok, retry := l.Allow(clientIP(r, s.cfg.TrustCloudflare, s.cfg.TrustedProxy)); !ok {
			secs := int((retry + time.Second - 1) / time.Second)
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			writeErr(w, http.StatusTooManyRequests, errRateLimited)
			return
		}
		if r.Method != method {
			w.Header().Set("Allow", method)
			writeErr(w, http.StatusMethodNotAllowed, errMethod)
			return
		}
		h(w, r)
	}
}

// rawPuzzle validates the date, hides future days, and loads game's puzzle
// file. On failure it has already written the response.
func (s *Server) rawPuzzle(w http.ResponseWriter, r *http.Request, game string) (date string, raw json.RawMessage, ok bool) {
	date = r.PathValue("date")
	if !puzzles.ValidDate(date) {
		writeErr(w, http.StatusBadRequest, errBadDate)
		return "", nil, false
	}
	// ISO dates compare correctly as strings. Future days are 404 so
	// tomorrow's answer cannot be probed.
	if date > s.now().In(s.cfg.Location).Format("2006-01-02") {
		writeErr(w, http.StatusNotFound, errNotFound)
		return "", nil, false
	}
	raw, err := s.puzzles.ForDate(game, date)
	if err != nil {
		if errors.Is(err, puzzles.ErrNotFound) {
			writeErr(w, http.StatusNotFound, errNotFound)
		} else {
			writeErr(w, http.StatusInternalServerError, errInternal)
		}
		return "", nil, false
	}
	return date, raw, true
}

// puzzleFor is rawPuzzle for Guess the Word, decoded.
func (s *Server) puzzleFor(w http.ResponseWriter, r *http.Request) (date string, p guesstheword.Puzzle, ok bool) {
	date, raw, ok := s.rawPuzzle(w, r, guesstheword.Game)
	if !ok {
		return "", p, false
	}
	p, err := guesstheword.ParsePuzzle(raw)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, errInternal)
		return "", p, false
	}
	return date, p, true
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	date, _, ok := s.puzzleFor(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, infoResponse{Date: date, Length: guesstheword.WordLength, MaxAttempts: guesstheword.MaxAttempts})
}

func (s *Server) handleGuess(w http.ResponseWriter, r *http.Request) {
	_, p, ok := s.puzzleFor(w, r)
	if !ok {
		return
	}
	var req guessRequest
	if !decodeBody(w, r, maxGuessBody, &req) {
		return
	}

	attempt := 1 // omitted: never treated as the final attempt
	if req.Attempt != nil {
		attempt = *req.Attempt
	}
	if attempt < 1 || attempt > guesstheword.MaxAttempts {
		writeErr(w, http.StatusBadRequest, errBadAttempt)
		return
	}
	guess, err := guesstheword.CheckGuess(req.Guess)
	switch {
	case errors.Is(err, guesstheword.ErrInvalidGuess):
		writeErr(w, http.StatusBadRequest, errBadGuess)
		return
	case errors.Is(err, guesstheword.ErrNotInList):
		writeErr(w, http.StatusBadRequest, errNotInList)
		return
	case err != nil:
		writeErr(w, http.StatusInternalServerError, errInternal)
		return
	}

	res := guesstheword.Score(p.Answer, guess)
	out := guessResponse{Result: res[:], Solved: guesstheword.Solved(res)}
	if out.Solved || attempt == guesstheword.MaxAttempts {
		out.Answer = p.Answer
	}
	writeJSON(w, http.StatusOK, out)
}

// decodeBody reads a single JSON value of at most limit bytes into v, rejecting
// other content types, unknown fields and trailing data. On failure it has
// already written the response.
func decodeBody(w http.ResponseWriter, r *http.Request, limit int64, v any) bool {
	ct := r.Header.Get("Content-Type")
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	if strings.ToLower(strings.TrimSpace(ct)) != "application/json" {
		writeErr(w, http.StatusUnsupportedMediaType, errMediaType)
		return false
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeBodyErr(w, err)
		return false
	}
	if _, err := dec.Token(); err != io.EOF { // trailing data of any kind
		if err == nil {
			writeErr(w, http.StatusBadRequest, errBadJSON)
		} else {
			writeBodyErr(w, err)
		}
		return false
	}
	return true
}

func writeBodyErr(w http.ResponseWriter, err error) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		writeErr(w, http.StatusRequestEntityTooLarge, errTooLarge)
		return
	}
	writeErr(w, http.StatusBadRequest, errBadJSON)
}
