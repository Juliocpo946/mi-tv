package api

import (
	"log"
	"slices"
	"sync"
	"time"

	"mi-tv/internal/channels"
)

const (
	quickWorkers = 20
	deepWorkers  = 30
)

// Categorías que no quieres ver.
var hiddenCategories = []string{"Religious"}

func isHidden(c channels.Channel) bool {
	return slices.ContainsFunc(c.Categories, func(cat string) bool {
		return slices.Contains(hiddenCategories, cat)
	})
}

func (s *Server) deactivate(id string) {
	if err := s.db.Deactivate(id); err != nil {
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
	saved, err := s.db.Channels()
	if err != nil {
		log.Println(err)
		return
	}
	// La lista se descarga en cada revisión para detectar cambios.
	merged := channels.Merge(channels.LoadAll(s.sources), saved)

	// Los ocultos no se revisan; si ya estaban guardados, se desactivan.
	list := []channels.Channel{}
	for _, c := range merged {
		if isHidden(c) {
			s.deactivate(c.ID)
		} else {
			list = append(list, c)
		}
	}

	var mu sync.Mutex
	alive := []channels.Channel{}
	down := []channels.Channel{}
	parallel(list, quickWorkers, func(c channels.Channel) {
		ok := slices.ContainsFunc(c.URLs, channels.ScanAlive)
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
		s.deactivate(c.ID)
	}
	log.Printf("fase 1: %d de %d responden", len(alive), len(list))

	parallel(alive, deepWorkers, func(c channels.Channel) {
		if !slices.ContainsFunc(c.URLs, channels.Works) {
			log.Printf("descartado en fase 2: %s (%s)", c.Name, c.Source)
			s.deactivate(c.ID)
		} else if err := s.db.Save(c); err != nil {
			log.Println(err)
		}
	})
	if err := s.db.AssignNumbers(); err != nil {
		log.Println("no se pudo numerar:", err)
	}
	s.updateGuide()
	log.Println("revisión terminada")
}