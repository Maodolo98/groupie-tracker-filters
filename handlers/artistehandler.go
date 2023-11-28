package handlers

import (
	"fmt"
	"net/http"
	"strconv"
)

func ArtisteHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		d.ErrorNum = 405
		d.ErrorText = "Method Not Allowed"
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return
	}
	id := GetId(r.URL.Path)
	Id := id
	fmt.Println(Id)
	if Id <= 0 || Id >= 53 {
		d.ErrorNum = 400
		d.ErrorText = "bad Request"
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return
	}
	idString := strconv.Itoa(Id)
	location, err3 := FetchLocation(Champ.Locations + "/" + idString)
	if err3 != nil {
		d.ErrorNum = 500
		d.ErrorText = "Internal server Error "
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return
	}

	concert, err4 := FetchConcertDate(Champ.Dates + "/" + idString)
	if err4 != nil || concert.Id == 0 {
		d.ErrorNum = 500
		d.ErrorText = "Internal server Error "
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return
	}

	relat, err5 := FetchRelations(Champ.Relation + "/" + idString)
	if err5 != nil || relat.Id == 0 {
		d.ErrorNum = 500
		d.ErrorText = "Internal server Error "
		w.WriteHeader(d.ErrorNum)
		RenderError(w, r, d)
		return
	}
	fmt.Println(relat)

	detail := map[string]interface{}{
		"infos":     objetMap["Artistes"][Id-1],
		"Locations": location,
		"Concert":   concert,
		"Relation":  relat,
	}

	RenderTemplate(w, r, "artist.html", detail)
}

func GetId(s string) int {
	var id int
	for _, x := range objetMap["Artistes"] {
		if ("/" + x.Name) == s {
			id = x.ID
		}
	}
	return id
}
