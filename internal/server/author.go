package server

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/crackthebrackets"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/findthetheme"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/groupthewords"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/minicrossword"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/internal/ratelimit"
)

// authorGames are the games with hand-written puzzles, in page order.
var authorGames = []string{groupthewords.Name, crackthebrackets.Name, findthetheme.Name, minicrossword.Name}

const (
	// maxAuthorBody caps a puzzle upload (the default cap on every body).
	maxAuthorBody = defaultMaxBody
	// authorAhead is how far ahead a puzzle may be queued.
	authorAhead = 3 * 366 * 24 * time.Hour
	// authorPage is the static page, served only while authoring is on.
	authorPage = "author.html"
)

// Author API error codes.
const (
	errUnauthorized   = "unauthorized"
	errBadPuzzle      = "invalid_puzzle"
	errNotWorksafe    = "not_worksafe"
	errExists         = "exists"
	errDateOutOfRange = "date_out_of_range"
)

type authorGame struct {
	Slug  string   `json:"slug"`
	Title string   `json:"title"`
	Dates []string `json:"dates"`
}

type authorWrite struct {
	Puzzle  json.RawMessage `json:"puzzle"`
	Replace bool            `json:"replace"`
}

// authoring reports whether the authoring page and APIs are on: a token is
// set and puzzles come from PUZZLES_DIR (config requires both together).
func (s *Server) authoring() bool {
	return s.cfg.AuthorToken != "" && s.cfg.PuzzlesDir != "" && s.puzzles != nil
}

// registerAuthor serves the author APIs when authoring is on. Otherwise
// nothing is registered and the paths fall through to JSON 404s.
func (s *Server) registerAuthor(mux *http.ServeMux) {
	if !s.authoring() {
		return
	}
	s.authorLimiter = ratelimit.New(60, 30, s.now)
	mux.HandleFunc("/api/author/queue", s.authorOnly(map[string]http.HandlerFunc{http.MethodGet: s.handleAuthorQueue}))
	mux.HandleFunc("/api/author/puzzles/{game}/{date}", s.authorOnly(map[string]http.HandlerFunc{
		http.MethodGet: s.handleAuthorRead,
		http.MethodPut: s.handleAuthorWrite,
	}))
}

// authorOnly rate limits every request (before anything else, so token
// guesses count), checks the method, then requires the token.
func (s *Server) authorOnly(byMethod map[string]http.HandlerFunc) http.HandlerFunc {
	allow := make([]string, 0, len(byMethod))
	for m := range byMethod {
		allow = append(allow, m)
	}
	slices.Sort(allow)
	return func(w http.ResponseWriter, r *http.Request) {
		if ok, retry := s.authorLimiter.Allow(clientIP(r, s.cfg.TrustCloudflare, s.cfg.TrustedProxy)); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int((retry+time.Second-1)/time.Second))))
			writeErr(w, http.StatusTooManyRequests, errRateLimited)
			return
		}
		h, ok := byMethod[r.Method]
		if !ok {
			w.Header().Set("Allow", strings.Join(allow, ", "))
			writeErr(w, http.StatusMethodNotAllowed, errMethod)
			return
		}
		if !s.authorized(r) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="scrumjam-author"`)
			writeErr(w, http.StatusUnauthorized, errUnauthorized)
			return
		}
		h(w, r)
	}
}

// authorized reports whether r carries exactly one "Authorization: Bearer
// <AUTHOR_TOKEN>" header. Both sides are hashed first so the comparison takes
// the same time whatever the length.
func (s *Server) authorized(r *http.Request) bool {
	v := r.Header.Values("Authorization")
	if len(v) != 1 || len(v[0]) < 7 || !strings.EqualFold(v[0][:7], "bearer ") {
		return false
	}
	got := sha256.Sum256([]byte(v[0][7:]))
	want := sha256.Sum256([]byte(s.cfg.AuthorToken))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}

// authorGameFor resolves the {game} path value against the authoring list.
func authorGameFor(slug string) (games.Game, bool) {
	for _, name := range authorGames {
		if slug == name {
			return games.Lookup(name)
		}
	}
	return nil, false
}

// handleAuthorQueue lists every date with a puzzle for each authored game,
// future ones included (the public APIs never list those).
func (s *Server) handleAuthorQueue(w http.ResponseWriter, _ *http.Request) {
	today := s.now().In(s.cfg.Location).Format(time.DateOnly)
	list := make([]authorGame, 0, len(authorGames))
	for _, name := range authorGames {
		g, ok := games.Lookup(name)
		if !ok {
			continue
		}
		dates, err := s.puzzles.Dates(name)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, errInternal)
			return
		}
		if dates == nil {
			dates = []string{}
		}
		list = append(list, authorGame{Slug: name, Title: g.Title(), Dates: dates})
	}
	writeJSON(w, http.StatusOK, map[string]any{"today": today, "games": list})
}

// handleAuthorRead returns a day's puzzle file, answers included, for editing.
func (s *Server) handleAuthorRead(w http.ResponseWriter, r *http.Request) {
	g, ok := authorGameFor(r.PathValue("game"))
	if !ok {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	date := r.PathValue("date")
	if !puzzles.ValidDate(date) {
		writeErr(w, http.StatusBadRequest, errBadDate)
		return
	}
	raw, err := s.puzzles.ForDate(g.Name(), date)
	switch {
	case errors.Is(err, puzzles.ErrNotFound):
		writeErr(w, http.StatusNotFound, errNotFound)
	case err != nil:
		writeErr(w, http.StatusInternalServerError, errInternal)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"date": date, "puzzle": raw})
	}
}

// handleAuthorWrite checks a puzzle with the game's own validator and the
// worksafe list, then writes PUZZLES_DIR/<game>/<date>.json atomically. An
// existing file is replaced only when the request says so.
func (s *Server) handleAuthorWrite(w http.ResponseWriter, r *http.Request) {
	g, ok := authorGameFor(r.PathValue("game"))
	if !ok {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	date := r.PathValue("date")
	if !puzzles.ValidDate(date) {
		writeErr(w, http.StatusBadRequest, errBadDate)
		return
	}
	// Past days are the archive and stay as played; today may be fixed.
	now := s.now().In(s.cfg.Location)
	if date < now.Format(time.DateOnly) || date > now.Add(authorAhead).Format(time.DateOnly) {
		writeErr(w, http.StatusBadRequest, errDateOutOfRange)
		return
	}
	var req authorWrite
	if !decodeBody(w, r, maxAuthorBody, &req) {
		return
	}
	var file bytes.Buffer
	if len(req.Puzzle) == 0 || req.Puzzle[0] != '{' || json.Compact(&file, req.Puzzle) != nil || g.Validate(file.Bytes()) != nil {
		writeErr(w, http.StatusBadRequest, errBadPuzzle)
		return
	}
	if !worksafePuzzle(g, file.Bytes()) {
		writeErr(w, http.StatusBadRequest, errNotWorksafe)
		return
	}
	file.WriteByte('\n')
	created, err := writePuzzle(s.cfg.PuzzlesDir, g.Name(), date, file.Bytes(), req.Replace)
	switch {
	case errors.Is(err, fs.ErrExist):
		writeErr(w, http.StatusConflict, errExists)
		return
	case err != nil:
		s.log.Warn("author_write", "game", g.Name(), "errType", "write_failed")
		writeErr(w, http.StatusInternalServerError, errInternal)
		return
	}
	s.log.Info("author_write", "game", g.Name(), "date", date, "created", created)
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]any{"date": date, "created": created})
}

// worksafePuzzle reports whether no string in the puzzle file, and no word
// the game derives from it, is on the worksafe list.
func worksafePuzzle(g games.Game, raw json.RawMessage) bool {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return false
	}
	var clean func(any) bool
	clean = func(v any) bool {
		switch v := v.(type) {
		case string:
			return !worksafe.TextDenied(v)
		case []any:
			for _, x := range v {
				if !clean(x) {
					return false
				}
			}
		case map[string]any:
			for k, x := range v {
				if worksafe.TextDenied(k) || !clean(x) {
					return false
				}
			}
		}
		return true
	}
	if !clean(v) {
		return false
	}
	if wg, ok := g.(games.Worded); ok {
		words, err := wg.Words(raw)
		if err != nil {
			return false
		}
		for _, word := range words {
			if worksafe.Denied(word) {
				return false
			}
		}
	}
	return true
}

// writePuzzle writes data to <game>/<date>.json under dir, through os.Root so
// nothing outside dir can be touched. game and date must already be
// validated. It writes a temporary file and then links it into place (refused
// if the file exists, which returns fs.ErrExist) or, with replace, renames it
// over the old one; readers see the old file or the new one, never part.
func writePuzzle(dir, game, date string, data []byte, replace bool) (created bool, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false, err
	}
	defer root.Close()
	if err := root.MkdirAll(game, 0o755); err != nil {
		return false, err
	}
	final := path.Join(game, date+".json")
	var suffix [8]byte
	_, _ = rand.Read(suffix[:])
	tmp := path.Join(game, ".tmp-"+hex.EncodeToString(suffix[:]))
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return false, err
	}
	defer root.Remove(tmp) // a no-op once renamed
	if _, err := f.Write(data); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	// Link fails if the name exists, so two writers cannot both create it.
	if err := root.Link(tmp, final); err == nil {
		return true, nil
	} else if !errors.Is(err, fs.ErrExist) {
		return false, err
	}
	if !replace {
		return false, fs.ErrExist
	}
	return false, root.Rename(tmp, final)
}
