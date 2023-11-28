package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type errorData struct {
	Num  int
	Text string
}

func RenderTemplate(w http.ResponseWriter, r *http.Request, page string, data interface{}) {
	t, error := template.ParseFiles("html/" + page)
	if error != nil {
		http.Error(w, "page web", 500)
		return
	}
	t.Execute(w, data)
}

func RenderError(w http.ResponseWriter, r *http.Request, data interface{}) {
	t, error := template.ParseFiles("html/errors.html")
	if error != nil {
		http.Error(w, "page web non trouvee", 500)
		return
	}

	t.Execute(w, data)
}

