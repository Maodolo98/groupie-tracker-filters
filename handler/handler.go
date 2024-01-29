package handler

import (
	p "gp/filtre"
	t "gp/getters"
	m "gp/structure"
	"html/template"
	"net/http"
	"strconv"
)

var objetMap map[string][]m.Artist

func HomePageHandler(w http.ResponseWriter, r *http.Request) {

	d := m.Data{}
	if r.Method != http.MethodGet {
		d.ErrorNum = 405
		d.ErrorText = "Method Not Allowed"
		w.WriteHeader(d.ErrorNum)
		ErrorHandler(w, r, d)
		return
	}
	if r.URL.Path != "/" {
		d.ErrorNum = 404
		d.ErrorText = "Page Not Found"
		w.WriteHeader(404)
		ErrorHandler(w, r, d)
		return
	}
	// Endpoint pour obtenir les artistes depuis l'API
	artists, err :=  Fetch2()
	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	f := p.Filter(r)
	result := []m.Artist{}
	for _, v := range artists {
		if p.HasString(f, v.Name) {
			result = append(result, v)
		}
	}

	var tab []m.Location
	for i := 1; i <= 52; i++ {
		location,err1:=Fetch1(i)
		if err1 != nil {
			d.ErrorNum = 500
			d.ErrorText = "internal server error   location"
			w.WriteHeader(500)
			ErrorHandler(w, r, d)
		}
		tab = append(tab, location)
	}
	// Utilisez un modèle HTML pour afficher les données des artistes
	tmpl, err := template.ParseFiles("./templeteHtml/index.html")

	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	objetMap = map[string][]m.Artist{
		"Artistes": result,
	}
	detaill := map[string]interface{}{
		"Artiste":   result,
		"Locations": tab,
	}
	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, detaill); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}


func Fetch1 (i int ) (m.Location, error){
	location, err1 := t.GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + strconv.Itoa(i))

		return location, err1
}
func Fetch2 () ([]m.Artist, error){
	artists, err := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	return artists , err

}