package api

import (
	"log"
	"slices"
	"sync"
	"time"

	"mi-tv/internal/channels"
)

const (
	quickWorkers = 100 // en la Pi, prueba con 40
	deepWorkers  = 200 // en la Pi, prueba con 80
)

func (s *Server) isDead(id string) bool {
	s.deadMu.RLock()
	defer s.deadMu.RUnlock()
	return s.dead[id]
}

func (s *Server) setStatus(id string, ok bool) {
	s.deadMu.Lock()
	s.dead[id] = !ok
	s.deadMu.Unlock()
	if err := s.db.SetStatus(id, ok); err != nil {
		log.Println(err)
	}
}

func parallel(list []channels.Channel, workers int, work func(channels.Channel)) {
	jobs := make(chan channels.Channel)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range jobs {
				work(c)
			}
		}()
	}
	for _, c := range list {
		jobs <- c
	}
	close(jobs)
	wg.Wait()
}

// Scan revisa todos los canales y repite cada 6 horas.
func (s *Server) Scan() {
	for {
		s.scanOnce()
		time.Sleep(6 * time.Hour)
	}
}

func (s *Server) scanOnce() {
	var mu sync.Mutex
	alive := []channels.Channel{}
	down := []channels.Channel{}

	parallel(s.list, quickWorkers, func(c channels.Channel) {
		ok := slices.ContainsFunc(c.URLs, channels.Alive)
		mu.Lock()
		defer mu.Unlock()
		if ok {
			alive = append(alive, c)
		} else {
			down = append(down, c)
		}
	})

	if len(alive) == 0 {
		log.Println("ningún canal responde; revisa tu conexión")
		return
	}
	for _, c := range down {
		s.setStatus(c.ID, false)
	}
	log.Printf("fase 1: %d de %d responden", len(alive), len(s.list))

	parallel(alive, deepWorkers, func(c channels.Channel) {
		s.setStatus(c.ID, slices.ContainsFunc(c.URLs, channels.Works))
	})

	total := 0
	bySource := map[string]int{}
	for _, c := range s.list {
		if !s.isDead(c.ID) {
			total++
			bySource[c.Source]++
		}
	}
	log.Printf("revisión terminada: quedan %d de %d", total, len(s.list))
	log.Printf("por plataforma: %v", bySource)
}