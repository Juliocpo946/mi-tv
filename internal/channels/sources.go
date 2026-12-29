package channels

import "log"

type Source struct{ Name, URL string }

// LoadAll junta las fuentes. El orden define la prioridad.
func LoadAll(sources []Source) []Channel {
	all := []Channel{}
	byID := map[string]int{}
	byName := map[string]int{}

	for _, src := range sources {
		list, err := Load(src.URL)
		if err != nil {
			log.Printf("%s no cargó: %v", src.Name, err)
			continue
		}
		log.Printf("%s: %d canales", src.Name, len(list))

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
	return all
}