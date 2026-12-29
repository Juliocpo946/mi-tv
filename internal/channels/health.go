package channels

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var checker = &http.Client{Timeout: 5 * time.Second}

const (
	limitedHost = "jmp2.uk"
	pause       = time.Second // súbela si sigue saliendo 429
)

var (
	paceMu sync.Mutex
	next   time.Time
)

// wait reparte turnos para no saturar el servidor.
func wait(u string) {
	if !strings.Contains(u, limitedHost) {
		return
	}
	paceMu.Lock()
	if now := time.Now(); next.Before(now) {
		next = now
	}
	turn := next
	next = next.Add(pause)
	paceMu.Unlock()
	time.Sleep(time.Until(turn))
}

// scanGet espera su turno y reintenta si el servidor responde 429.
func scanGet(u string) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		wait(u)
		res, err := checker.Get(u)
		if err != nil || res.StatusCode != http.StatusTooManyRequests || attempt == 3 {
			return res, err
		}
		seconds, _ := strconv.Atoi(res.Header.Get("Retry-After"))
		res.Body.Close()
		time.Sleep(time.Duration(min(max(seconds, 10), 120)) * time.Second)
	}
}

// ok: un 429 no significa que el canal esté caído.
func ok(res *http.Response, err error) bool {
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK || res.StatusCode == http.StatusTooManyRequests
}

// Alive revisa sin esperar turno; se usa al reproducir.
func Alive(u string) bool { return ok(checker.Get(u)) }

// ScanAlive revisa respetando el límite; se usa en el escaneo.
func ScanAlive(u string) bool { return ok(scanGet(u)) }

// Works indica si el enlace responde y la transmisión avanza.
func Works(u string) bool { return ScanAlive(u) && !frozen(u) }

func readPlaylist(u string) (string, *url.URL) {
	res, err := scanGet(u)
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