package channels

import (
	"bufio"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Channel struct {
	ID         string   `json:"id"`
	Number     int      `json:"number"`
	Name       string   `json:"name"`
	Source     string   `json:"source"`
	Logo       string   `json:"logo"`
	Categories []string `json:"categories"`
	Quality    string   `json:"quality"`
	URLs       []string `json:"-"`
	Active     bool     `json:"-"`
	CheckedAt  string   `json:"-"`
}

var (
	attrs      = regexp.MustCompile(`([\w-]+)="([^"]*)"`)
	extinf     = regexp.MustCompile(`^#EXTINF:-?\d+(?:\s+[\w-]+="[^"]*")*\s*,(.*)$`)
	tags       = regexp.MustCompile(`\s*(\(\d+p\)|\[[^\]]*\])`)
	resolution = regexp.MustCompile(`\((\d+p)\)`)
	quality    = regexp.MustCompile(`@(SD|HD|FHD)$`)
	nonAlnum   = regexp.MustCompile(`[^a-z0-9]+`)
	accents    = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
)

// Canales que quieres ocultar, por nombre.
var blockedNames = []string{
	"El Chavo TV", "Bromas Gags - Just for Laughs", "Daria", "La Familia del Barrio",
	"Baby Shark TV", "Dora La Exploradora", "PAW Patrol Patrulla de Cachorros",
	"Pluto TV Junior", "Pluto TV Kids", "El Reino Infantil",
}

// Categorías que quieres ocultar por completo.
var hiddenCategories = []string{
	"Religious", "South Park", "Novelas", "Anime & Gaming", "Education",
	"Legislative", "Zona Paranormal", "Weather", "Estilo de Vida",
	"Reality", "Travel", "Family", "Culture",
}

// En estas categorías solo se muestran los canales listados.
var allowedByCategory = map[string][]string{
	"Curiosidad": {
		"Misterios Medicos", "Monstruos de Rio", "Pluto TV Documentales",
		"Pluto TV Historia", "Pluto TV Naturaleza",
	},
	"Retro":   {"Popeye"},
	"Comedia": {"Mr. Bean Animated"},
}

// Hidden indica si el canal está bloqueado por nombre o categoría.
func Hidden(c Channel) bool {
	name := slug(c.Name)
	blocked := slices.ContainsFunc(blockedNames, func(b string) bool {
		return strings.HasPrefix(name+"-", slug(b)+"-")
	})
	return blocked || slices.ContainsFunc(c.Categories, func(category string) bool {
		if slices.Contains(hiddenCategories, category) {
			return true
		}
		allowed, limited := allowedByCategory[category]
		return limited && !slices.ContainsFunc(allowed, func(a string) bool { return slug(a) == name })
	})
}

func slug(s string) string {
	s = accents.Replace(strings.ToLower(s))
	return strings.Trim(nonAlnum.ReplaceAllString(s, "-"), "-")
}

// parse lee los datos de una línea #EXTINF.
func parse(line, raw string) Channel {
	a := map[string]string{}
	for _, m := range attrs.FindAllStringSubmatch(line, -1) {
		a[m[1]] = m[2]
	}
	c := Channel{
		Name:       strings.TrimSpace(tags.ReplaceAllString(raw, "")),
		ID:         slug(quality.ReplaceAllString(a["tvg-id"], "")),
		Logo:       a["tvg-logo"],
		Categories: []string{},
	}
	if c.ID == "" {
		c.ID = slug(c.Name)
	}
	for _, g := range strings.Split(a["group-title"], ";") {
		if g != "" && g != "Undefined" {
			c.Categories = append(c.Categories, g)
		}
	}
	if m := resolution.FindStringSubmatch(raw); m != nil {
		c.Quality = m[1]
	}
	return c
}

func Load(listURL string) ([]Channel, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Get(listURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la lista respondió %s", res.Status)
	}

	list := []Channel{}
	index := map[string]int{}
	var current Channel
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if m := extinf.FindStringSubmatch(line); m != nil {
			current = Channel{}
			if !strings.Contains(strings.ToLower(m[1]), "[geo-blocked]") {
				current = parse(line, m[1])
			}
		} else if current.Name != "" && strings.HasPrefix(line, "http") {
			// Los enlaces de YouTube no abren con ytdl=no.
			if !strings.Contains(line, "youtube.com") && !strings.Contains(line, "youtu.be") {
				if i, ok := index[current.ID]; ok {
					list[i].URLs = append(list[i].URLs, line)
				} else {
					current.URLs = []string{line}
					index[current.ID] = len(list)
					list = append(list, current)
				}
			}
			current = Channel{}
		}
	}
	return list, sc.Err()
}