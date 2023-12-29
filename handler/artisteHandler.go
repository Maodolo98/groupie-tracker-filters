package handler

import (
	g "gp/getters"
	s "gp/structure"
	"html/template"
	"net/http"
	"strconv"
)

func ArtisteHandler(w http.ResponseWriter, r *http.Request) {
	d := s.Data{}
	if r.Method!=http.MethodGet{
		d.ErrorNum = 405
		d.ErrorText = "Method Not Allowed"
		w.WriteHeader(d.ErrorNum)
		ErrorHandler(w, r, d)
		return
	}
	//id := r.URL.Query().Get("id")
	id := GetId(r.URL.Path)
	if id <= 0 || id >= 53 {
		d.ErrorNum = 400
		d.ErrorText = "bad Request"
		w.WriteHeader(d.ErrorNum)
		ErrorHandler(w, r, d)
		return
	}
	ID := strconv.Itoa(id)
	location, err1 := g.GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + ID)
	if err1 != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error   location"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	concert, err2 := g.GetDate("https://groupietrackers.herokuapp.com/api/dates/" + ID)
	if err2 != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error concert"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	relation, err3 := g.GetRelation("https://groupietrackers.herokuapp.com/api/relation/" + ID)
	if err3 != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error relation"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	//Id, _ := strconv.Atoi(id)
	detail := map[string]interface{}{
		"infos":     objetMap["Artistes"][id-1],
		"Locations": location,
		"Concerts":  concert,
		"Relations": relation,
	}

	tmpl, err := template.ParseFiles("./templeteHtml/artist.html")

	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}

	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, detail); err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		//http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}
func GetId(s string) int {
	var id int
	for _, x := range objetMap["Artistes"] {
		if ("/" + x.Name) == s {
			id = x.Id
		}
	}
	return id
}
