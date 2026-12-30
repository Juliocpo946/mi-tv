package channels

import (
	"log"
	"time"
)

const (
	loadAttempts = 3
	loadPause    = 5 * time.Second
)

type Source struct{ Name, URL string }

func loadWithRetry(src Source) ([]Channel, error) {
	for attempt := 1; ; attempt++ {
		list, err := Load(src.URL)
		if err == nil || attempt == loadAttempts {
			return list, err
		}
		log.Printf("[CHANNELS] [WARN] %s: intento %d falló: %v", src.Name, attempt, err)
		time.Sleep(time.Duration(attempt) * loadPause)
	}
}

// LoadAll junta las fuentes; el orden define la prioridad.
// El segundo valor es false si alguna no cargó.
func LoadAll(sources []Source) ([]Channel, bool) {
	all := []Channel{}
	byID := map[string]int{}
	byName := map[string]int{}
	complete := true

	for _, src := range sources {
		list, err := loadWithRetry(src)
		if err != nil {
			log.Printf("[CHANNELS] [ERROR] %s no cargó: %v", src.Name, err)
			complete = false
			continue
		}
		log.Printf("[CHANNELS] [INFO] %s: %d canales", src.Name, len(list))

		for _, c := range list {
			i, ok := byID[c.ID]
			if !ok {
				i, ok = byName[slug(c.Name)]
			}
			if ok {
				all[i].URLs = append(all[i].URLs, c.URLs...) // respaldo
				continue
			}
			c.Source = src.Name
			byID[c.ID] = len(all)
			byName[slug(c.Name)] = len(all)
			all = append(all, c)
		}
	}
	return all, complete
}