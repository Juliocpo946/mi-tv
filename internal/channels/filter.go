package channels

import (
	"log"
	"regexp"
)

const (
	spanishList  = "https://iptv-org.github.io/iptv/languages/spa.m3u"
	localSource = "México"
)

var spanishSources = map[string]bool{localSource: true, "Pluto TV": true, "Plex": true}

var spanishName = regexp.MustCompile(`(?i)(español|espanol|latino|en espa)`)

// Filter conserva los canales en español.
func Filter(list []Channel) []Channel {
	ref, err := Load(spanishList)
	if err != nil {
		log.Println("no cargó la lista en español:", err)
	}
	spanish := map[string]bool{}
	for _, c := range ref {
		spanish[c.ID] = true
		spanish[slug(c.Name)] = true
	}

	result := []Channel{}
	for _, c := range list {
		if spanishSources[c.Source] || spanish[c.ID] ||
			spanish[slug(c.Name)] || spanishName.MatchString(c.Name) {
			result = append(result, c)
		}
	}
	log.Printf("filtro: quedan %d de %d", len(result), len(list))
	return result
}