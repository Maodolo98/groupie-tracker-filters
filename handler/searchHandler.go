// handlers.go
package handler

import (
	"gp/getters"
	s "gp/structure"
	"html/template"
	"net/http"
)

// Importez les packages nécessaires

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	d := s.Data{}
	if r.Method != http.MethodGet {
		d.ErrorNum = 405
		d.ErrorText = "Method Not Allowed"
		w.WriteHeader(d.ErrorNum)
		ErrorHandler(w, r, d)
		return
	}
	searchTerm := r.URL.Query().Get("q")
	if searchTerm == "" {
		http.Redirect(w,r,"/",302)
		return
	}
	searchResults, err := getters.PerformSearch(searchTerm)
	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return

	}
	if len(searchResults) == 0 {
		seachvHandler(w, r)
		return
	}

	// Utilisez un modèle HTML pour afficher les résultats de la recherche
	tmpl, err := template.ParseFiles("./templeteHtml/search_results.html")
	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}

	// Affichez les résultats dans la réponse HTML
	if err := tmpl.Execute(w, searchResults); err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
}
