package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	_ "github.com/liljimmyk99/Scrum-Jam/internal/games/all" // register the games
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
)

// maxMoveBody caps a move request body; histories are small.
const maxMoveBody = 4 << 10

// Guess the Word is not a games.Game, so its list entry is written here.
const guessTheWordBlurb = "Find the five-letter word in six tries."

type gameLink struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Blurb string `json:"blurb"`
}

// registerGames serves every registered game on the same two routes:
// GET /api/{game}/{date} and POST /api/{game}/{date}/move.
func (s *Server) registerGames(mux *http.ServeMux) {
	mux.HandleFunc("/api/games", handleGameList)
	if s.puzzles == nil {
		return
	}
	mux.HandleFunc("/api/archive", s.limited(http.MethodGet, s.handleArchive))
	mux.HandleFunc("/api/{game}/{date}", s.limited(http.MethodGet, s.handleGameInfo))
	mux.HandleFunc("/api/{game}/{date}/move", s.limited(http.MethodPost, s.handleGameMove))
}

func handleGameList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeErr(w, http.StatusMethodNotAllowed, errMethod)
		return
	}
	list := []gameLink{{Slug: guesstheword.Game, Title: "Guess the Word", Blurb: guessTheWordBlurb}}
	for _, g := range games.All() {
		list = append(list, gameLink{Slug: g.Name(), Title: g.Title(), Blurb: g.Blurb()})
	}
	writeJSON(w, http.StatusOK, map[string][]gameLink{"games": list})
}

// gameFor resolves the game and loads its puzzle; on failure it has already
// written the response.
func (s *Server) gameFor(w http.ResponseWriter, r *http.Request) (games.Game, json.RawMessage, string, bool) {
	g, ok := games.Lookup(r.PathValue("game"))
	if !ok {
		writeErr(w, http.StatusNotFound, errNotFound)
		return nil, nil, "", false
	}
	date, raw, ok := s.rawPuzzle(w, r, g.Name())
	if !ok {
		return nil, nil, "", false
	}
	return g, raw, date, true
}

func (s *Server) handleGameInfo(w http.ResponseWriter, r *http.Request) {
	g, raw, date, ok := s.gameFor(w, r)
	if !ok {
		return
	}
	info, err := g.Info(raw)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, errInternal)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"date": date, "puzzle": info})
}

func (s *Server) handleGameMove(w http.ResponseWriter, r *http.Request) {
	g, raw, _, ok := s.gameFor(w, r)
	if !ok {
		return
	}
	var body json.RawMessage
	if !decodeBody(w, r, maxMoveBody, &body) {
		return
	}
	reply, err := g.Move(raw, body)
	var rejected *games.Rejected
	switch {
	case errors.As(err, &rejected):
		writeErr(w, http.StatusBadRequest, rejected.Code)
	case err != nil:
		writeErr(w, http.StatusInternalServerError, errInternal)
	default:
		writeJSON(w, http.StatusOK, reply)
	}
}
