package main

import (
	"fmt"
	g "gp/getters"
	ff "gp/handler"
	"net/http"
)

func main() {
	// Créez un gestionnaire de fichiers statiques pour le répertoire "static".
	staticHandler := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", staticHandler))
	// Configuration du serveur HTTP
	http.HandleFunc("/", ff.HomePageHandler)
	http.HandleFunc("/search", ff.SearchHandler)
	artists, err := g.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return
	}
	for _, artiste := range artists {
		http.HandleFunc("/"+artiste.Name, ff.ArtisteHandler)
	}
	// Démarrer le serveur sur le port 8080
	fmt.Println("Serveur en cours d'exécution sur le port 8080...")
	http.ListenAndServe(":8080", nil)
}
