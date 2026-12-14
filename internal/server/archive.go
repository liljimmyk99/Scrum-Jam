package server

import (
	"net/http"
	"slices"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
)

// maxArchiveDays caps how many past dates are listed per game (newest kept).
const maxArchiveDays = 366

type archiveGame struct {
	Slug  string   `json:"slug"`
	Title string   `json:"title"`
	Dates []string `json:"dates"`
}

type archiveResponse struct {
	Today string        `json:"today"`
	Games []archiveGame `json:"games"`
}

// handleArchive lists, per daily game, the dates before today that have a
// puzzle, newest first. Today and future days are never listed; the puzzle
// routes refuse future days on their own.
func (s *Server) handleArchive(w http.ResponseWriter, _ *http.Request) {
	today := s.now().In(s.cfg.Location).Format(time.DateOnly)
	list := []archiveGame{{Slug: guesstheword.Game, Title: "Guess the Word"}}
	for _, g := range games.All() {
		list = append(list, archiveGame{Slug: g.Name(), Title: g.Title()})
	}
	for i := range list {
		dates, err := s.puzzles.Dates(list[i].Slug)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, errInternal)
			return
		}
		list[i].Dates = pastDates(dates, today)
	}
	writeJSON(w, http.StatusOK, archiveResponse{Today: today, Games: list})
}

// pastDates keeps the sorted ISO dates before today, newest first, at most
// maxArchiveDays of them. Never nil, so the JSON is always a list.
func pastDates(sorted []string, today string) []string {
	n, _ := slices.BinarySearch(sorted, today) // index of the first date >= today
	past := slices.Clone(sorted[max(0, n-maxArchiveDays):n])
	slices.Reverse(past)
	if past == nil {
		past = []string{}
	}
	return past
}
