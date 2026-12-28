package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"mi-tv/internal/channels"
)

func send(w http.ResponseWriter, command ...string) {
	c, err := dialMPV()
	if err != nil {
		http.Error(w, "mpv no está abierto", http.StatusBadGateway)
		return
	}
	defer c.Close()
	if err := json.NewEncoder(c).Encode(map[string]any{"command": command}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	list, err := channels.Load("https://iptv-org.github.io/iptv/countries/mx.m3u")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("%d canales cargados", len(list))

	http.HandleFunc("GET /api/channels", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})

	http.HandleFunc("POST /api/play/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 0 || id >= len(list) {
			http.NotFound(w, r)
			return
		}
		send(w, "loadfile", list[id].URL)
	})

	http.HandleFunc("POST /api/pause", func(w http.ResponseWriter, r *http.Request) {
		send(w, "cycle", "pause")
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}