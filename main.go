package main

import (
	"fmt"
	f "gp/filter"
	g "gp/getters"
	h "gp/handler"
	"net/http"
)

func main() {
	// Créez un gestionnaire de fichiers statiques pour le répertoire "static".
	staticHandler := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", staticHandler))
	// Configuration du serveur HTTP
	http.HandleFunc("/", h.HomePageHandler)
	http.HandleFunc("/search", h.SearchHandler)
	artists, err := g.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return
	}
	minCreationDate := 1957
	maxCreationDate := 2022
	artists = f.FilterByCreationDate(artists, minCreationDate, maxCreationDate)
	if err != nil {
		fmt.Println("Erreur lors de l'application du filtre par date de création:", err)
		return
	}

	minFirstAlbumDate := 1957
	maxFirstAlbumDate := 2020
	artists = f.FilterByFirstAlbumDate(artists, minFirstAlbumDate, maxFirstAlbumDate)
	if err != nil {
		fmt.Println("Erreur lors de l'application du filtre par date du premier album:", err)
		return
	}

	minMembers := 1
	maxMembers := 7
	artists = f.FilterByMemberCount(artists, minMembers, maxMembers)
	if err != nil {
		fmt.Println("Erreur lors de l'application du filtre par nombre de membres:", err)
		return
	}

	locationFilter := "Seattle" // Remplacez par le lieu de concert spécifié par l'utilisateur
	artists = f.FilterByLocation(artists, locationFilter)
	for _, artiste := range artists {
		http.HandleFunc("/"+artiste.Name, h.ArtisteHandler)
	}
	// Démarrer le serveur sur le port 8080
	fmt.Println("Serveur en cours d'exécution sur le port 8080...")
	http.ListenAndServe(":8080", nil)
}
