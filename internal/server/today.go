package server

import (
	"net/http"
	"time"
)

// handleToday answers with today's date in the configured zone, so the
// browser does not depend on its own clock or time zone.
func (s *Server) handleToday(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeErr(w, http.StatusMethodNotAllowed, errMethod)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"date": s.now().In(s.cfg.Location).Format(time.DateOnly)})
}
