package channels

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var checker = &http.Client{Timeout: 5 * time.Second}

// Alive indica si el enlace responde.
func Alive(u string) bool {
	res, err := checker.Get(u)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}

// Works indica si el enlace responde y la transmisión avanza.
func Works(u string) bool { return Alive(u) && !frozen(u) }

func readPlaylist(u string) (string, *url.URL) {
	res, err := checker.Get(u)
	if err != nil {
		return "", nil
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil || res.StatusCode != http.StatusOK {
		return "", nil
	}
	return string(body), res.Request.URL
}

// frozen indica si la lista HLS no avanza.
func frozen(u string) bool {
	body, base := readPlaylist(u)
	if strings.Contains(body, "#EXT-X-STREAM-INF") {
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if ref, err := base.Parse(line); err == nil {
				u = ref.String()
				body, _ = readPlaylist(u)
			}
			break
		}
	}
	if !strings.Contains(body, "#EXTINF") {
		return false // no se puede saber
	}
	if strings.Contains(body, "#EXT-X-ENDLIST") {
		return true
	}
	time.Sleep(15 * time.Second)
	later, _ := readPlaylist(u)
	return later == body
}
