package main

import (
	"log"
	"net/http"

	"mi-tv/internal/api"
	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

const listURL = "https://iptv-org.github.io/iptv/countries/mx.m3u"

var sources = []channels.Source{{Name: "México", URL: listURL}}

func main() {
	list := channels.LoadAll(sources)
	if len(list) == 0 {
		log.Fatal("la lista está vacía")
	}

	db, err := store.Open("mi-tv.db")
	if err != nil {
		log.Fatal(err)
	}

	server := api.New(list, db)
	go server.Watch()
	go server.Scan()

	log.Println("servidor en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", server.Routes()))
}