package handlers

import (
	"fmt"
	"net/http"
)

type Form struct {
	output    string
	ErrorNum  int
	ErrorText string
}

type API struct {
	Artists   string `json:"artists"`
	Locations string `json:"locations"`
	Dates     string `json:"dates"`
	Relation  string `json:"relation"`
}

type Artists struct {
	ID           int                 `json:"id"`
	Image        string              `json:"image"`
	Name         string              `json:"name"`
	Members      []string            `json:"members"`
	CreationDate int                 `json:"creationDate"`
	FirstAlbum   string              `json:"firstAlbum"`
	Relation     string              `json:"relations"`
	Concerts     map[string][]string `json:"datesLocations"`
}
type Locations struct {
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
}

type ConcertDate struct {
	Id    int      `json:"id"`
	Dates []string `json:"dates"`
}

type Relations struct {
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

var Champ API
var objetMap map[string][]Artists
var d Form
var AllData []Artists

func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		d.ErrorNum = 404
		d.ErrorText = "Page  Not found"
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return

	}
	// Appel à la fonction Filter pour obtenir les données filtrées
	filteredData := Filter(r)
	Champ2, err := GetInApi(Champ)
	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "Internal server Error "
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return
	}
	Champ = Champ2
	fmt.Println(Champ.Artists)

	fmt.Println("******************")

	art, err1 := FetchArtiste(Champ.Artists)
	if err1 != nil {
		d.ErrorNum = 500
		d.ErrorText = "Internal server Error "
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return
	}
	objetMap = map[string][]Artists{
		"Artistes": art,
	}

	// Utilisez les données filtrées dans le modèle
	RenderTemplate(w, r, "index.html", PageData{Artistes: filteredData})
}
