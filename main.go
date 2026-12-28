package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("POST /api/pause", func(w http.ResponseWriter, r *http.Request) {
		c, err := dialMPV()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer c.Close()
		fmt.Fprintln(c, `{"command":["cycle","pause"]}`)
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}