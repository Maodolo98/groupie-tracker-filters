package handler

import (
	s "gp/structure"
	"html/template"
	"net/http"
)

func ErrorHandler(w http.ResponseWriter, r *http.Request, d s.Data) {
	// Compiler le modèle HTML
	t, err := template.ParseFiles("templeteHtml/error.html")
	if err != nil {
		// En cas d'échec de la compilation du modèle, renvoyer une erreur HTTP 500 directement
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	if err := t.Execute(w, d); err != nil {
		// En cas d'échec de l'exécution du modèle, renvoyer une erreur HTTP 500 directement
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
