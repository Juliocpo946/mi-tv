package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
	"io"
	"net/url"
	"strings"
	"mi-tv/internal/store"

	"mi-tv/internal/channels"
)

func send(w http.ResponseWriter, command ...string) bool {
	c, err := dialMPV()
	if err != nil {
		http.Error(w, "mpv no está abierto", http.StatusBadGateway)
		return false
	}
	defer c.Close()
	if err := json.NewEncoder(c).Encode(map[string]any{"command": command}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return false
	}
	return true
}

func alive(url string) bool {
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func onlyAlive(list []channels.Channel) []channels.Channel {
	var wg sync.WaitGroup
	limit := make(chan struct{}, 20) // máximo 20 revisiones a la vez

	for i := range list {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()

			urls := []string{}
			for _, u := range list[i].URLs {
				if alive(u) {
					urls = append(urls, u)
				}
			}
			list[i].URLs = urls
		}()
	}
	wg.Wait()

	result := []channels.Channel{}
	for _, c := range list {
		if len(c.URLs) > 0 {
			result = append(result, c)
		}
	}
	return result
}

func readPlaylist(u string) (string, *url.URL) {
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(u)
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

func main() {
	list, err := channels.Load("https://iptv-org.github.io/iptv/countries/mx.m3u")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("revisando canales...")
    list = onlyAlive(list)
    log.Printf("%d canales disponibles", len(list))

	if len(list) == 0 {
		log.Fatal("la lista está vacía")
	}

	var mu sync.Mutex
	current := -1

	// Se llama siempre con mu bloqueado.
	// Se llama siempre con mu bloqueado.
    play := func(w http.ResponseWriter, id int) {
    	current = id // así "Siguiente" no se atora en un canal caído
    	for _, u := range list[id].URLs {
    		if !alive(u) && !frozen(u) {
    			log.Printf("enlace caído: %s %s", list[id].Name, u)
    			continue
    		}
    		send(w, "set_property", "force-media-title", list[id].Name)
    		if send(w, "loadfile", u) {
    			json.NewEncoder(w).Encode(list[id])
    		}
    		return
    	}
    	http.Error(w, "canal no disponible", http.StatusBadGateway)
    }

	step := func(delta int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			id := 0
			if current >= 0 {
				id = (current + delta + len(list)) % len(list)
			}
			play(w, id)
		}
	}

	http.HandleFunc("GET /api/channels", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(list)
	})

	http.HandleFunc("POST /api/play/{id}", func(w http.ResponseWriter, r *http.Request) {
	    for i, c := range list {
	    	if c.ID == r.PathValue("id") {
	    		mu.Lock()
	    		defer mu.Unlock()
	    		play(w, i)
	    		return
	    	}
	    }
	    http.NotFound(w, r)
    })

	http.HandleFunc("POST /api/next", step(1))
	http.HandleFunc("POST /api/prev", step(-1))

	http.HandleFunc("POST /api/pause", func(w http.ResponseWriter, r *http.Request) {
		send(w, "cycle", "pause")
	})

	db, err := store.Open("mi-tv.db")
    if err != nil {
    	log.Fatal(err)
    }
    
    http.HandleFunc("GET /api/favorites", func(w http.ResponseWriter, r *http.Request) {
    	ids, err := db.List()
    	if err != nil {
    		http.Error(w, err.Error(), 500)
    		return
    	}
    	json.NewEncoder(w).Encode(ids)
    })
    
    setFavorite := func(value bool) http.HandlerFunc {
    	return func(w http.ResponseWriter, r *http.Request) {
    		if err := db.Set(r.PathValue("id"), value); err != nil {
    			http.Error(w, err.Error(), 500)
    		}
    	}
    }
    http.HandleFunc("PUT /api/favorites/{id}", setFavorite(true))
    http.HandleFunc("DELETE /api/favorites/{id}", setFavorite(false))

	log.Fatal(http.ListenAndServe(":8080", nil))
}