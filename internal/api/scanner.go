package api

import (
	"log"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

const (
	workers       = 20
	checkAttempts = 2
	attemptPause  = 5 * time.Second
	checkInterval = 6 * time.Hour
	retryInterval = time.Hour
	minOfflineGap = 5 * time.Second
	maxOfflineGap = 5 * time.Minute
	resumeWindow  = 24 * time.Hour
	progressEvery = 25
)

var netMu sync.Mutex // un solo aviso de red a la vez

func (s *Server) deactivate(id string) {
	if err := s.db.Deactivate(id); err != nil {
		log.Printf("[STORE] [ERROR] no se desactivó %s: %v", id, err)
	}
}

func (s *Server) setRun(run int, value string) {
	if err := s.db.SetRunDay(run, value); err != nil {
		log.Printf("[STORE] [ERROR] no se guardó el avance: %v", err)
	}
}

// applyRules aplica filtros y numeración a lo guardado, sin internet ni revisión.
func (s *Server) applyRules() {
	saved, err := s.db.Channels()
	if err != nil {
		log.Printf("[STORE] [ERROR] no se leyeron los canales: %v", err)
		return
	}
	hidden := 0
	for _, c := range saved {
		if c.Active && channels.Hidden(c) {
			s.deactivate(c.ID)
			hidden++
		}
	}
	if err := s.db.AssignNumbers(); err != nil {
		log.Printf("[STORE] [ERROR] no se pudo numerar: %v", err)
		return
	}
	log.Printf("[SCANNER] [INFO] filtros aplicados: %d canales ocultados", hidden)
}

// waitOnline espera hasta que haya internet.
func (s *Server) waitOnline() {
	netMu.Lock()
	defer netMu.Unlock()
	for gap := minOfflineGap; !channels.Online(s.sources); gap = min(gap*2, maxOfflineGap) {
		log.Printf("[NET] [WARN] sin internet; reintento en %s", gap)
		time.Sleep(gap)
	}
}

// check no cuenta como falla lo que ocurre sin internet.
func (s *Server) check(c channels.Channel) bool {
	for attempt := 1; attempt <= checkAttempts; {
		if slices.ContainsFunc(c.URLs, channels.Works) {
			return true
		}
		if !channels.Online(s.sources) {
			s.waitOnline()
			continue
		}
		if attempt++; attempt <= checkAttempts {
			time.Sleep(attemptPause)
		}
	}
	return false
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
	s.applyRules()
	for {
		s.waitOnline()
		day := time.Now().Format(time.DateOnly)
		scanned := s.db.RunDay(store.ScanRun) == day
		if !scanned && s.scanOnce() {
			s.setRun(store.ScanRun, day)
			scanned = true
		}
		guided := s.updateGuide()

		pause := checkInterval
		if !scanned || !guided {
			pause = retryInterval
		}
		log.Printf("[SCANNER] [INFO] canales al día: %t, guía al día: %t; próxima comprobación en %s", scanned, guided, pause)
		time.Sleep(pause)
	}
}

// scanStart devuelve el inicio de la revisión pendiente, o abre una nueva.
func (s *Server) scanStart() string {
	stored := s.db.RunDay(store.ScanStart)
	if t, err := time.Parse(time.RFC3339, stored); err == nil && time.Since(t) < resumeWindow {
		log.Printf("[SCANNER] [INFO] se reanuda la revisión iniciada %s", t.Local().Format(time.DateTime))
		return stored
	}
	now := time.Now().UTC().Format(time.RFC3339)
	s.setRun(store.ScanStart, now)
	return now
}

// scanOnce guarda cada canal al revisarlo e indica si la revisión quedó completa.
func (s *Server) scanOnce() bool {
	saved, err := s.db.Channels()
	if err != nil {
		log.Printf("[STORE] [ERROR] no se leyeron los canales: %v", err)
		return false
	}
	start := s.scanStart()
	checked := map[string]bool{}
	for _, c := range saved {
		checked[c.ID] = c.CheckedAt >= start
	}

	// La lista se descarga en cada revisión para detectar cambios.
	fresh, loaded := channels.LoadAll(s.sources)
	pending := []channels.Channel{}
	for _, c := range channels.Merge(fresh, saved) {
		switch {
		case channels.Hidden(c):
			s.deactivate(c.ID)
		case !checked[c.ID]:
			pending = append(pending, c)
		}
	}
	total := len(pending)
	log.Printf("[SCANNER] [INFO] %d canales por revisar", total)

	var done, failed atomic.Int32
	parallel(pending, workers, func(c channels.Channel) {
		if !s.check(c) {
			log.Printf("[SCANNER] [WARN] descartado: %s (%s)", c.Name, c.Source)
			s.deactivate(c.ID)
		} else if err := s.db.Save(c); err != nil {
			log.Printf("[STORE] [ERROR] no se guardó %s: %v", c.Name, err)
			failed.Add(1)
		}
		if n := done.Add(1); n%progressEvery == 0 || int(n) == total {
			log.Printf("[SCANNER] [INFO] avance: %d de %d", n, total)
		}
	})
	if err := s.db.AssignNumbers(); err != nil {
		log.Printf("[STORE] [ERROR] no se pudo numerar: %v", err)
		return false
	}
	if !loaded || failed.Load() > 0 {
		return false
	}
	s.setRun(store.ScanStart, "")
	return true
}