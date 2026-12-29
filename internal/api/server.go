// Package api expone las rutas HTTP.
package api

import (
	"encoding/json"
	"net/http"
	"sync"

	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

type Server struct {
	list    []channels.Channel
	db      *store.Store
	mu      sync.Mutex // protege current
	current int
	deadMu  sync.RWMutex // protege dead
	dead    map[string]bool
}

func New(list []channels.Channel, db *store.Store) *Server {
	return &Server{list: list, db: db, current: -1, dead: db.Dead()}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/channels", s.channels)
	mux.HandleFunc("GET /api/current", s.getCurrent)
	mux.HandleFunc("POST /api/play/{id}", s.playByID)
	mux.HandleFunc("POST /api/next", s.step(1))
	mux.HandleFunc("POST /api/prev", s.step(-1))
	mux.HandleFunc("POST /api/pause", s.pause)
	mux.HandleFunc("GET /api/favorites", s.favorites)
	mux.HandleFunc("PUT /api/favorites/{id}", s.setFavorite(true))
	mux.HandleFunc("DELETE /api/favorites/{id}", s.setFavorite(false))
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
