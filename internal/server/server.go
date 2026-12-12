// Package server wires the HTTP handler: static files today, game APIs as they land.
package server

import (
	"io/fs"
	"net/http"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
	"github.com/liljimmyk99/Scrum-Jam/web"
)

// Server holds what handlers share.
type Server struct {
	cfg  config.Config
	site fs.FS
}

// New returns a Server serving the embedded site.
func New(cfg config.Config) *Server {
	return &Server{cfg: cfg, site: web.Files}
}

// Handler returns the root handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("GET /", http.FileServerFS(s.site))
	return mux
}
