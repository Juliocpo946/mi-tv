package api

import (
	"log"
	"slices"
	"sync"
	"time"

	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

const (
	quickWorkers  = 20
	deepWorkers   = 30
	checkInterval = 6 * time.Hour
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
		log.Printf("[STORE] [ERROR] no se desactivó %s: %v", id, err)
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

// Scan revisa canales y guía una vez al día, aunque reinicies el servidor.
func (s *Server) Scan() {
	for {
		day := time.Now().Format(time.DateOnly)
		if s.db.RunDay(store.ScanRun) != day && s.scanOnce() {
			if err := s.db.SetRunDay(store.ScanRun, day); err != nil {
				log.Printf("[STORE] [ERROR] no se guardó la revisión: %v", err)
			}
		}
		s.updateGuide()
		time.Sleep(checkInterval)
	}
}

// scanOnce indica si la revisión terminó.
func (s *Server) scanOnce() bool {
	saved, err := s.db.Channels()
	if err != nil {
		log.Printf("[STORE] [ERROR] no se leyeron los canales: %v", err)
		return false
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
		log.Println("[SCANNER] [ERROR] ningún canal responde; revisa tu conexión")
		return false
	}
	for _, c := range down {
		s.deactivate(c.ID)
	}

	parallel(alive, deepWorkers, func(c channels.Channel) {
		if !slices.ContainsFunc(c.URLs, channels.Works) {
			s.deactivate(c.ID)
		} else if err := s.db.Save(c); err != nil {
			log.Printf("[STORE] [ERROR] no se guardó %s: %v", c.Name, err)
		}
	})
	if err := s.db.AssignNumbers(); err != nil {
		log.Printf("[STORE] [ERROR] no se pudo numerar: %v", err)
	}
	return true
}