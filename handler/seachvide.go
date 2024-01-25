package handler

import (
	s "gp/structure"
	"html/template"
	"net/http"
)

func seachvHandler(w http.ResponseWriter, r *http.Request) {
	d := s.Data{}
	if r.Method!=http.MethodGet{
		d.ErrorNum = 405
		d.ErrorText = "Method Not Allowed"
		w.WriteHeader(d.ErrorNum)
		ErrorHandler(w, r, d)
		return
	}
	// Compiler le modèle HTML
	t, err := template.ParseFiles("templeteHtml/searchvide.html")
	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	if err := t.Execute(w, r); err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
}
