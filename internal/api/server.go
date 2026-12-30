// Package api expone las rutas HTTP.
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

type Server struct {
	sources []channels.Source
	db      *store.Store
	mu      sync.Mutex // protege current
	current string     // id del canal actual
}

func New(sources []channels.Source, db *store.Store) *Server {
	if err := db.EnsureGuide(); err != nil {
		log.Fatal(err)
	}
	return &Server{sources: sources, db: db}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/channels", s.channels)
	mux.HandleFunc("GET /api/guide/{id}", s.programs)
	mux.HandleFunc("GET /api/current", s.getCurrent)
	mux.HandleFunc("POST /api/play/{id}", s.playByID)
	mux.HandleFunc("POST /api/next", s.step(1))
	mux.HandleFunc("POST /api/prev", s.step(-1))
	mux.HandleFunc("POST /api/pause", s.pause)
	mux.HandleFunc("POST /api/key/{key}", s.pressKey)
	mux.HandleFunc("GET /api/favorites", s.favorites)
	mux.HandleFunc("PUT /api/favorites/{id}", s.setFavorite(true))
	mux.HandleFunc("DELETE /api/favorites/{id}", s.setFavorite(false))
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}