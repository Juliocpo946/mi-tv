package api

import (
	"errors"
	"log"
	"net/http"

	"mi-tv/internal/channels"
	"mi-tv/internal/player"
)

var errUnavailable = errors.New("canal no disponible")

// play se llama siempre con mu bloqueado.
func (s *Server) play(i int) error {
	s.current = i // así "Siguiente" no se atora en un canal caído
	c := s.list[i]
	for _, u := range c.URLs {
		if !channels.Alive(u) {
			log.Printf("enlace caído: %s %s", c.Name, u)
			continue
		}
		if err := player.Load(u, c.Name); err != nil {
			return err
		}
		if err := s.db.SetLast(c.ID); err != nil {
			log.Println(err)
		}
		return nil
	}
	return errUnavailable
}

func (s *Server) respond(w http.ResponseWriter, i int) {
	if err := s.play(i); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, s.list[i])
}

func (s *Server) indexOf(id string) int {
	for i, c := range s.list {
		if c.ID == id {
			return i
		}
	}
	return -1
}

// Restore reproduce el último canal visto.
func (s *Server) Restore() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.indexOf(s.db.Last()); i >= 0 {
		if err := s.play(i); err != nil {
			log.Println("no se pudo restaurar el canal:", err)
		}
	}
}

func (s *Server) channels(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.list)
}

func (s *Server) getCurrent(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current < 0 {
		writeJSON(w, nil)
		return
	}
	writeJSON(w, s.list[s.current])
}

func (s *Server) playByID(w http.ResponseWriter, r *http.Request) {
	i := s.indexOf(r.PathValue("id"))
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.respond(w, i)
}

func (s *Server) step(delta int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		i := 0
		if s.current >= 0 {
			i = (s.current + delta + len(s.list)) % len(s.list)
		}
		s.respond(w, i)
	}
}

func (s *Server) pause(w http.ResponseWriter, r *http.Request) {
	if err := player.TogglePause(); err != nil {
		http.Error(w, "mpv no está abierto", http.StatusBadGateway)
	}
}
