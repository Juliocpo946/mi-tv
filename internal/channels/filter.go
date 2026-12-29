package channels

import (
	"log"
	"regexp"
)

const spanishList = "https://iptv-org.github.io/iptv/languages/spa.m3u"

var spanishSources = map[string]bool{
	"Colombia": true, "Argentina": true, "Chile": true, "Perú": true,
	"España": true, "Pluto TV": true, "Plex": true,
}

var spanishName = regexp.MustCompile(`(?i)(español|espanol|latino|en espa)`)

var excluded = regexp.MustCompile(`(?i)(news|noticia|sport|deporte|music|música|religi|shop|compras)`)

var categories = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"Anime y animación", regexp.MustCompile(`(?i)(anime|animation|animaci|cartoon|toons)`)},
	{"Infantil", regexp.MustCompile(`(?i)(\bkids|infantil|children|junior)`)},
	{"Series", regexp.MustCompile(`(?i)(series|comedy|comedia|novela|drama)`)},
	{"Películas", regexp.MustCompile(`(?i)(movie|pel[ií]cula|\bcine|\bfilm)`)},
}

func category(c Channel) string {
	if excluded.MatchString(c.Group + " " + c.Name) {
		return ""
	}
	for _, text := range []string{c.Group, c.Name} {
		for _, cat := range categories {
			if cat.pattern.MatchString(text) {
				return cat.name
			}
		}
	}
	return ""
}

// Filter conserva México completo y, del resto, el entretenimiento en español.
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
	count := map[string]int{}
	for _, c := range list {
		if c.Source == "México" {
			c.Category = "México"
		} else {
			isSpanish := spanishSources[c.Source] || spanish[c.ID] ||
				spanish[slug(c.Name)] || spanishName.MatchString(c.Name)
			if !isSpanish {
				continue
			}
			if c.Category = category(c); c.Category == "" {
				continue
			}
		}
		count[c.Category]++
		result = append(result, c)
	}
	log.Printf("filtro: quedan %d de %d %v", len(result), len(list), count)
	return result
}