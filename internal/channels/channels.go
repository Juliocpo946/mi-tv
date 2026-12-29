package channels

import (
	"bufio"
	"fmt"
	"net/http"
	"regexp"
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

// Nombres en minúsculas que quieras ocultar.
var blocked = []string{"el chavo tv"}

func isBlocked(raw string) bool {
	name := strings.ToLower(raw)
	if strings.Contains(name, "[geo-blocked]") {
		return true
	}
	for _, b := range blocked {
		if name == b || strings.HasPrefix(name, b+" ") {
			return true
		}
	}
	return false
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
			if !isBlocked(m[1]) {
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