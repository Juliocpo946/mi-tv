package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"time"

	"mi-tv/internal/channels"
	"mi-tv/internal/player"
)

const (
	watchPause   = 2 * time.Second
	offlinePause = 15 * time.Second
)

var errUnavailable = errors.New("canal no disponible")

func indexOf(list []channels.Channel, id string) int {
	return slices.IndexFunc(list, func(c channels.Channel) bool { return c.ID == id })
}

// all lee los canales de la base.
func (s *Server) all() []channels.Channel {
	list, err := s.db.Channels()
	if err != nil {
		log.Printf("[STORE] [ERROR] no se leyeron los canales: %v", err)
	}
	return list
}

// play se llama siempre con mu bloqueado.
func (s *Server) play(c channels.Channel) error {
	s.current = c.ID // así "Siguiente" no se atora en un canal caído
	// El aviso sale antes de revisar el enlace; el canal anterior sigue mientras tanto.
	player.Loading(fmt.Sprintf("Cargando %d · %s", c.Number, c.Name))
	for _, u := range c.URLs {
		if !channels.Alive(u) {
			log.Printf("[PLAYER] [WARN] enlace caído: %s %s", c.Name, u)
			continue
		}
		if err := player.Load(u, c.Name); err != nil {
			player.Loading("")
			return err
		}
		log.Printf("[PLAYER] [INFO] reproduciendo %d %s", c.Number, c.Name)
		if err := s.db.SetLast(c.ID); err != nil {
			log.Printf("[STORE] [ERROR] no se guardó el último canal: %v", err)
		}
		return nil
	}
	player.Loading("")
	return errUnavailable
}

func (s *Server) respond(w http.ResponseWriter, c channels.Channel) {
	if err := s.play(c); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, c)
}

// Restore reproduce el último canal visto. Devuelve false si falta internet.
func (s *Server) Restore() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.all()
	i := indexOf(list, s.db.Last())
	if i < 0 || !list[i].Active {
		return true
	}
	if err := s.play(list[i]); err != nil {
		log.Printf("[PLAYER] [ERROR] no se pudo restaurar el canal: %v", err)
		return channels.Online(s.sources)
	}
	return true
}

// Watch restaura el último canal cada vez que mpv se abre.
func (s *Server) Watch() {
	restored := false
	for {
		pause := watchPause
		if !player.Running() {
			restored = false
		} else if !restored {
			if restored = s.Restore(); !restored {
				pause = offlinePause
			}
		}
		time.Sleep(pause)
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
	// Si ya se está viendo, no se vuelve a cargar.
	if list[i].ID == s.current && player.Playing() {
		writeJSON(w, list[i])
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