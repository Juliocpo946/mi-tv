package api

import (
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"mi-tv/internal/channels"
	"mi-tv/internal/player"
)

var errUnavailable = errors.New("canal no disponible")

func indexOf(list []channels.Channel, id string) int {
	return slices.IndexFunc(list, func(c channels.Channel) bool { return c.ID == id })
}

// all lee los canales de la base.
func (s *Server) all() []channels.Channel {
	list, err := s.db.Channels()
	if err != nil {
		log.Println(err)
	}
	return list
}

// play se llama siempre con mu bloqueado.
func (s *Server) play(c channels.Channel) error {
	s.current = c.ID // así "Siguiente" no se atora en un canal caído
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

func (s *Server) respond(w http.ResponseWriter, c channels.Channel) {
	if err := s.play(c); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, c)
}

// Restore reproduce el último canal visto.
func (s *Server) Restore() {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.all()
	if i := indexOf(list, s.db.Last()); i >= 0 {
		if err := s.play(list[i]); err != nil {
			log.Println("no se pudo restaurar el canal:", err)
		}
	}
}

// Watch restaura el último canal cada vez que mpv se abre.
func (s *Server) Watch() {
	connected := false
	for {
		running := player.Running()
		if running && !connected {
			s.Restore()
		}
		connected = running
		time.Sleep(2 * time.Second)
	}
}

func (s *Server) channels(w http.ResponseWriter, r *http.Request) {
	result := []channels.Channel{}
	for _, c := range s.all() {
		if c.Active {
			result = append(result, c)
		}
	}
	writeJSON(w, result)
}

func (s *Server) getCurrent(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.all()
	if i := indexOf(list, s.current); i >= 0 {
		writeJSON(w, list[i])
		return
	}
	writeJSON(w, nil)
}

func (s *Server) playByID(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.all()
	i := indexOf(list, r.PathValue("id"))
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	s.respond(w, list[i])
}

func (s *Server) step(delta int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		list := s.all()
		n := len(list)
		i := indexOf(list, s.current)
		if i < 0 {
			i = -delta
		}
		for range n {
			i = (i + delta + n) % n
			if list[i].Active {
				s.respond(w, list[i])
				return
			}
		}
		http.Error(w, "no hay canales activos", http.StatusBadGateway)
	}
}

func (s *Server) pause(w http.ResponseWriter, r *http.Request) {
	if err := player.TogglePause(); err != nil {
		http.Error(w, "mpv no está abierto", http.StatusBadGateway)
	}
}
