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
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Source   string   `json:"source"`
	Category string   `json:"category"`
	Group    string   `json:"-"`
	URLs     []string `json:"-"`
}

var (
	tvgID      = regexp.MustCompile(`tvg-id="([^"]*)"`)
	groupTitle = regexp.MustCompile(`group-title="([^"]*)"`)
	extinf     = regexp.MustCompile(`^#EXTINF:-?\d+(?:\s+[\w-]+="[^"]*")*\s*,(.*)$`)
	tags       = regexp.MustCompile(`\s*(\(\d+p\)|\[[^\]]*\])`)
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
	name, id, group := "", "", ""
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if m := extinf.FindStringSubmatch(line); m != nil {
			name, id, group = "", "", ""
			if isBlocked(m[1]) {
				continue
			}
			name = strings.TrimSpace(tags.ReplaceAllString(m[1], ""))
			if g := groupTitle.FindStringSubmatch(line); g != nil {
				group = g[1]
			}
			if t := tvgID.FindStringSubmatch(line); t != nil {
				id = slug(quality.ReplaceAllString(t[1], ""))
			}
			if id == "" {
				id = slug(name)
			}
		} else if name != "" && strings.HasPrefix(line, "http") {
			// Los enlaces de YouTube no abren con ytdl=no.
			if strings.Contains(line, "youtube.com") || strings.Contains(line, "youtu.be") {
				name = ""
				continue
			}
			if i, ok := index[id]; ok {
				list[i].URLs = append(list[i].URLs, line)
			} else {
				index[id] = len(list)
				list = append(list, Channel{ID: id, Name: name, Group: group, URLs: []string{line}})
			}
			name = ""
		}
	}
	return list, sc.Err()
}