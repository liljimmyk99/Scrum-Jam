package server

import (
	"net/http"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
	"github.com/liljimmyk99/Scrum-Jam/internal/history"
	"github.com/liljimmyk99/Scrum-Jam/internal/ratelimit"
)

// maxResultBody caps a result body: {"solved":true,"score":12345}.
const maxResultBody = 256

// historyLimit is how many results the history API lists.
const historyLimit = 400

// WithHistory turns on team history and streaks, stored in st. Without it
// results are not recorded and GET /api/history says it is off.
func WithHistory(st *history.Store) Option { return func(s *Server) { s.history = st } }

// WithResultRateLimit sets the per-IP limit on recording results (default 12
// per minute, burst 6); a team sends one per game played.
func WithResultRateLimit(perMinute, burst int) Option {
	return func(s *Server) { s.resultPerMinute, s.resultBurst = perMinute, burst }
}

type resultRequest struct {
	Solved *bool `json:"solved"`
	Score  *int  `json:"score"`
}

type resultResponse struct {
	Recorded bool            `json:"recorded"`
	Streaks  history.Streaks `json:"streaks"`
	Result   history.Result  `json:"result"`
}

type historyEntry struct {
	history.Result
	Title string `json:"title"`
}

type historyResponse struct {
	Enabled bool             `json:"enabled"`
	Today   string           `json:"today,omitempty"`
	Streaks *history.Streaks `json:"streaks,omitempty"`
	Results []historyEntry   `json:"results,omitempty"`
}

// registerHistory serves GET /api/history (always; it says when history is
// off) and, with history on, POST /api/{game}/{date}/result.
func (s *Server) registerHistory(mux *http.ServeMux) {
	if s.puzzles == nil {
		mux.HandleFunc("/api/history", handleHistoryOff)
		return
	}
	mux.HandleFunc("/api/history", s.limited(http.MethodGet, s.handleHistory))
	if s.history == nil {
		return
	}
	s.resultLimiter = ratelimit.New(s.resultPerMinute, s.resultBurst, s.now)
	mux.HandleFunc("/api/{game}/{date}/result", s.limitedBy(s.resultLimiter, http.MethodPost, s.handleResult))
}

func handleHistoryOff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeErr(w, http.StatusMethodNotAllowed, errMethod)
		return
	}
	writeJSON(w, http.StatusOK, historyResponse{})
}

// gameTitle is the title of a daily game slug, or "" if there is none.
func gameTitle(slug string) string {
	if slug == guesstheword.Game {
		return "Guess the Word"
	}
	if g, ok := games.Lookup(slug); ok {
		return g.Title()
	}
	return ""
}

func (s *Server) today() string { return s.now().In(s.cfg.Location).Format(time.DateOnly) }

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	if s.history == nil {
		writeJSON(w, http.StatusOK, historyResponse{})
		return
	}
	today := s.today()
	streaks, err := s.history.Streaks(r.Context(), today)
	if err != nil {
		s.log.Warn("history", "errType", "read_failed")
		writeErr(w, http.StatusInternalServerError, errInternal)
		return
	}
	recent, err := s.history.Recent(r.Context(), today, historyLimit)
	if err != nil {
		s.log.Warn("history", "errType", "read_failed")
		writeErr(w, http.StatusInternalServerError, errInternal)
		return
	}
	out := historyResponse{Enabled: true, Today: today, Streaks: &streaks, Results: []historyEntry{}}
	for _, res := range recent {
		// A game removed since keeps its rows but is not listed.
		if title := gameTitle(res.Game); title != "" {
			out.Results = append(out.Results, historyEntry{Result: res, Title: title})
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleResult records how a daily game ended. The game must exist and the
// date must be a released day (today or past) that has a puzzle. Only the
// first result per game and day is kept, and only one sent on the day itself
// counts toward streaks: that is decided here, not by the client.
func (s *Server) handleResult(w http.ResponseWriter, r *http.Request) {
	game := r.PathValue("game")
	if gameTitle(game) == "" {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	date, _, ok := s.rawPuzzle(w, r, game)
	if !ok {
		return
	}
	var req resultRequest
	if !decodeBody(w, r, maxResultBody, &req) {
		return
	}
	if req.Solved == nil || req.Score == nil || *req.Score < 0 || *req.Score > history.MaxScore {
		writeErr(w, http.StatusBadRequest, errBadResult)
		return
	}
	res := history.Result{Game: game, Date: date, Solved: *req.Solved, Score: *req.Score, OnDay: date == s.today()}
	recorded, err := s.history.Record(r.Context(), res)
	if err != nil {
		s.log.Warn("result", "game", game, "errType", "write_failed")
		writeErr(w, http.StatusInternalServerError, errInternal)
		return
	}
	if recorded {
		s.log.Info("result", "game", game, "date", date, "onDay", res.OnDay)
	}
	streaks, err := s.history.Streaks(r.Context(), s.today())
	if err != nil {
		s.log.Warn("history", "errType", "read_failed")
		writeErr(w, http.StatusInternalServerError, errInternal)
		return
	}
	writeJSON(w, http.StatusOK, resultResponse{Recorded: recorded, Streaks: streaks, Result: res})
}
