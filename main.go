package main

import (
	"log"
	"net/http"

	"mi-tv/internal/api"
	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

const listURL = "https://iptv-org.github.io/iptv/countries/mx.m3u"

func main() {
	list, err := channels.Load(listURL)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("revisando canales...")
	list = channels.OnlyAlive(list)
	log.Printf("%d canales disponibles", len(list))
	if len(list) == 0 {
		log.Fatal("la lista está vacía")
	}

	db, err := store.Open("mi-tv.db")
	if err != nil {
		log.Fatal(err)
	}

	server := api.New(list, db)
	server.Restore()

	log.Println("servidor en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", server.Routes()))
}
