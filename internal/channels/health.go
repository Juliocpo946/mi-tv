package channels

import (
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	limitedHost  = "jmp2.uk"
	pause        = time.Second // súbela si el servidor sigue limitando
	checkTimeout = 5 * time.Second
	maxAttempts  = 3
	minRetry     = 10 * time.Second
	maxRetry     = 2 * time.Minute
	freezeWait   = 15 * time.Second
	maxPlaylist  = 1 << 20
)

var checker = &http.Client{Timeout: checkTimeout}

var (
	paceMu       sync.Mutex
	next         time.Time
	blockedUntil time.Time // nadie pide nada al host limitado antes de esta hora
)

func latest(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// wait reparte turnos y respeta el bloqueo común.
func wait(u string) {
	if !strings.Contains(u, limitedHost) {
		return
	}
	for {
		paceMu.Lock()
		turn := latest(latest(next, blockedUntil), time.Now())
		next = turn.Add(pause)
		paceMu.Unlock()
		time.Sleep(time.Until(turn))

		paceMu.Lock()
		free := !time.Now().Before(blockedUntil)
		paceMu.Unlock()
		if free {
			return
		}
	}
}

// backOff frena a todos los trabajadores, no solo al que recibió el 429.
func backOff(u string, d time.Duration) {
	if !strings.Contains(u, limitedHost) {
		time.Sleep(d)
		return
	}
	log.Printf("[HEALTH] [WARN] 429 en %s: pausa de %s", limitedHost, d)
	paceMu.Lock()
	defer paceMu.Unlock()
	blockedUntil = latest(blockedUntil, time.Now().Add(d))
}

func retryDelay(header string) time.Duration {
	seconds, _ := strconv.Atoi(header)
	return min(max(time.Duration(seconds)*time.Second, minRetry), maxRetry)
}

// scanGet espera su turno y reintenta si el servidor responde 429.
func scanGet(u string) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		wait(u)
		res, err := checker.Get(u)
		if err != nil || res.StatusCode != http.StatusTooManyRequests {
			return res, err
		}
		backOff(u, retryDelay(res.Header.Get("Retry-After")))
		if attempt == maxAttempts {
			return res, nil
		}
		res.Body.Close()
	}
}

// usable: un 429 no significa que el canal esté caído.
func usable(status int) bool {
	return status == http.StatusOK || status == http.StatusTooManyRequests
}

func ok(res *http.Response, err error) bool {
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return usable(res.StatusCode)
}

// Alive revisa sin esperar turno; se usa al reproducir.
func Alive(u string) bool { return ok(checker.Get(u)) }

// Online indica si responde al menos una de las fuentes.
func Online(sources []Source) bool {
	for _, s := range sources {
		res, err := checker.Head(s.URL)
		if err == nil {
			res.Body.Close()
			return true
		}
	}
	return false
}

// Works indica si el enlace responde y la transmisión avanza.
func Works(u string) bool {
	body, base, status := readPlaylist(u)
	return usable(status) && !frozen(u, body, base)
}

// readPlaylist devuelve estado 0 si hubo un error de red.
func readPlaylist(u string) (string, *url.URL, int) {
	res, err := scanGet(u)
	if err != nil {
		return "", nil, 0
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", nil, res.StatusCode
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxPlaylist))
	if err != nil {
		return "", nil, 0
	}
	return string(body), res.Request.URL, res.StatusCode
}

// frozen indica si la lista HLS no avanza.
func frozen(u, body string, base *url.URL) bool {
	if strings.Contains(body, "#EXT-X-STREAM-INF") {
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if ref, err := base.Parse(line); err == nil {
				u = ref.String()
				body, _, _ = readPlaylist(u)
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
	time.Sleep(freezeWait)
	later, _, _ := readPlaylist(u)
	return later == body
}