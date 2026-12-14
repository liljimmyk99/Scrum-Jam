// Package server wires the HTTP handler: static files today, game APIs as they land.
package server

import (
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
	"github.com/liljimmyk99/Scrum-Jam/internal/history"
	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/internal/ratelimit"
	"github.com/liljimmyk99/Scrum-Jam/web"
)

// Server holds what handlers share.
type Server struct {
	cfg     config.Config
	site    fs.FS
	now     func() time.Time
	puzzles *puzzles.Loader // nil when no puzzle file system was supplied
	limiter *ratelimit.Limiter
	// authorLimiter limits the author APIs; nil while authoring is off.
	authorLimiter *ratelimit.Limiter
	// history stores team results; nil while history is off (no DATA_DIR).
	history *history.Store
	// resultLimiter limits recording results; nil while history is off.
	resultLimiter *ratelimit.Limiter

	puzzleFS        fs.FS
	ratePerMinute   int
	rateBurst       int
	resultPerMinute int
	resultBurst     int

	roomState
}

// Option customises a Server.
type Option func(*Server)

// WithPuzzles sets the file system the daily puzzles are read from (rooted at
// the puzzles directory, e.g. os.DirFS("puzzles")). Without it the game APIs
// are not served.
func WithPuzzles(fsys fs.FS) Option { return func(s *Server) { s.puzzleFS = fsys } }

// WithClock sets the clock used to decide today's date and to rate limit
// (time.Now by default).
func WithClock(now func() time.Time) Option { return func(s *Server) { s.now = now } }

// WithRateLimit sets the per-IP limit on the game APIs: perMinute requests
// refilled per minute, up to burst at once. The default is 60 per minute,
// burst 20.
func WithRateLimit(perMinute, burst int) Option {
	return func(s *Server) { s.ratePerMinute, s.rateBurst = perMinute, burst }
}

// New returns a Server serving the embedded site and, if WithPuzzles is given,
// the game APIs.
func New(cfg config.Config, opts ...Option) *Server {
	s := &Server{cfg: cfg, site: web.Files, now: time.Now, ratePerMinute: 60, rateBurst: 20, resultPerMinute: 12, resultBurst: 6}
	s.roomState = defaultRoomState()
	for _, o := range opts {
		o(s)
	}
	if s.puzzleFS != nil {
		s.puzzles = puzzles.New(s.puzzleFS, cfg.Location, s.now)
		s.limiter = ratelimit.New(s.ratePerMinute, s.rateBurst, s.now)
	}
	s.startRooms()
	return s
}

// Handler returns the root handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/today", s.handleToday)
	s.registerGuessTheWord(mux)
	s.registerGames(mux)
	s.registerHistory(mux)
	s.registerRooms(mux)
	s.registerAuthor(mux)
	// Any other API path answers in JSON, not with the not-found page.
	apiNotFound := func(w http.ResponseWriter, _ *http.Request) {
		writeErr(w, http.StatusNotFound, errNotFound)
	}
	mux.HandleFunc("/api", apiNotFound)
	mux.HandleFunc("/api/", apiNotFound)
	// Registered without a method so it does not conflict with the API routes,
	// which handle their own methods (to answer in JSON).
	files := http.FileServerFS(s.site)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !s.servable(r.URL.Path) {
			s.notFound(w)
			return
		}
		files.ServeHTTP(w, r)
	})
	return secure(mux, s.cfg.TeamsTab)
}

// servable reports whether urlPath is a file of the site, or its root (the
// index page). Other directories are not, so nothing is ever listed.
func (s *Server) servable(urlPath string) bool {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if name == "" {
		return true
	}
	if name == authorPage && !s.authoring() {
		return false
	}
	// fs.Stat refuses names that fail fs.ValidPath.
	info, err := fs.Stat(s.site, name)
	return err == nil && !info.IsDir()
}

// notFound answers 404 with the site's not-found page.
func (s *Server) notFound(w http.ResponseWriter) {
	page, err := fs.ReadFile(s.site, "404.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(page)))
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(page) // net/http drops the body for HEAD
}
