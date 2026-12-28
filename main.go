package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"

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

func main() {
	list, err := channels.Load("https://iptv-org.github.io/iptv/countries/mx.m3u")
	if err != nil {
		log.Fatal(err)
	}
	if len(list) == 0 {
		log.Fatal("la lista está vacía")
	}

	var mu sync.Mutex
	current := -1

	// Se llama siempre con mu bloqueado.
	play := func(w http.ResponseWriter, id int) {
		if send(w, "loadfile", list[id].URL) {
			current = id
			json.NewEncoder(w).Encode(list[id])
		}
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
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 0 || id >= len(list) {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		play(w, id)
	})

	http.HandleFunc("POST /api/next", step(1))
	http.HandleFunc("POST /api/prev", step(-1))

	http.HandleFunc("POST /api/pause", func(w http.ResponseWriter, r *http.Request) {
		send(w, "cycle", "pause")
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}