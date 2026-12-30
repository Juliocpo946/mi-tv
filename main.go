package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"mi-tv/internal/api"
	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

const (
	address = ":8080"
	dbPath  = "mi-tv.db"
)

var sources = []channels.Source{
	{Name: "México", URL: "https://iptv-org.github.io/iptv/countries/mx.m3u"},
	{Name: "Pluto TV", URL: "https://raw.githubusercontent.com/BuddyChewChew/app-m3u-generator/main/playlists/plutotv_mx.m3u"},
}

// logWriter antepone la fecha en el formato [YYYY-MM-DD HH:MM:SS].
type logWriter struct{ out io.Writer }

func (w logWriter) Write(p []byte) (int, error) {
	_, err := fmt.Fprintf(w.out, "[%s] %s", time.Now().Format(time.DateTime), p)
	return len(p), err
}

func main() {
	log.SetFlags(0)
	log.SetOutput(logWriter{os.Stderr})

	db, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("[STORE] [ERROR] no abre la base: %v", err)
	}
	server := api.New(sources, db)
	go server.Watch()
	go server.Scan()

	log.Printf("[HTTP] [INFO] servidor en %s", address)
	log.Fatalf("[HTTP] [ERROR] %v", http.ListenAndServe(address, server.Routes()))
}