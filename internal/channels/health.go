package channels

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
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

// OnlyAlive descarta los enlaces caídos o congelados.
func OnlyAlive(list []Channel) []Channel {
	var wg sync.WaitGroup
	limit := make(chan struct{}, 40) // revisiones simultáneas

	for i := range list {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()

			urls := []string{}
			for _, u := range list[i].URLs {
				if Alive(u) && !frozen(u) {
					urls = append(urls, u)
				}
			}
			list[i].URLs = urls
		}()
	}
	wg.Wait()

	result := []Channel{}
	for _, c := range list {
		if len(c.URLs) > 0 {
			result = append(result, c)
		}
	}
	return result
}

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
