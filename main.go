package main

import (
	"fmt"
	g "gpt/handlers"
	"net/http"
)

func main() {
	adresse := ":8080"
	fs := http.FileServer(http.Dir("static"))
	art, err := g.FetchArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return
	}
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/", g.HomePageHandler)

	for _, artiste := range art {
		http.HandleFunc("/"+artiste.Name, g.ArtisteHandler)
	}
	fmt.Print("http://localhost:8080")
	http.ListenAndServe(adresse, nil)
}
