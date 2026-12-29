package main

import (
	"log"
	"net/http"

	"mi-tv/internal/api"
	"mi-tv/internal/channels"
	"mi-tv/internal/store"
)

const repo = "https://raw.githubusercontent.com/BuddyChewChew/app-m3u-generator/main/playlists/"
const org = "https://iptv-org.github.io/iptv/countries/"

// El orden define la prioridad.
var sources = []channels.Source{
	{Name: "México", URL: org + "mx.m3u"},
	{Name: "Colombia", URL: org + "co.m3u"},
	{Name: "Argentina", URL: org + "ar.m3u"},
	{Name: "Chile", URL: org + "cl.m3u"},
	{Name: "Perú", URL: org + "pe.m3u"},
	{Name: "España", URL: org + "es.m3u"},
	{Name: "Pluto TV", URL: repo + "plutotv_mx.m3u"},
	{Name: "Plex", URL: repo + "plex_mx.m3u"},
	{Name: "Samsung TV Plus", URL: repo + "samsungtvplus_all.m3u"},
	{Name: "Tubi", URL: repo + "tubi_all.m3u"},
	{Name: "Roku", URL: repo + "roku_all.m3u"},
	{Name: "Free-TV", URL: "https://raw.githubusercontent.com/Free-TV/IPTV/master/playlist.m3u8"},
}

func main() {
	list := channels.Filter(channels.LoadAll(sources))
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