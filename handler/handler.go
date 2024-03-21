package handler

import (
	p "gp/filtre"
	t "gp/getters"
	m "gp/structure"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
)

var objetMap map[string][]m.Artist
var Tab []m.Location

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
	artists, err := Fetch2()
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

	// var tab []m.Location
	// for i := 1; i <= 52; i++ {
	// 	location,err1:=Fetch1(i)
	// 	if err1 != nil {
	// 		d.ErrorNum = 500
	// 		d.ErrorText = "internal server error   location"
	// 		w.WriteHeader(500)
	// 		ErrorHandler(w, r, d)
	// 	}
	// 	tab = append(tab, location)
	// }

	// Create a channel to receive location data
	// Create a wait group to wait for all Goroutines to finish
	// Fetch locations concurrently
	// Handle error
	// Send location data through the channel
	// Close the channel once all Goroutines finish
	// Collect location data from the channel
	shouldReturn := NewFunction()
	if shouldReturn {
		return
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
		"Locations": Tab,
	}
	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, detaill); err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
}

func Fetch2() ([]m.Artist, error) {
	artists, err := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	return artists, err

}
func NewFunction() bool {
	locationChan := make(chan m.Location)

	var wg sync.WaitGroup

	for i := 1; i <= 52; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			location, err := Fetch1(id)
			if err != nil {

				log.Printf("Error fetching location %d: %v\n", id, err)
				return
			}

			locationChan <- location
		}(i)
	}

	go func() {
		wg.Wait()
		close(locationChan)
	}()
	
	for location := range locationChan {
		Tab = append(Tab, location)
	}
	return false
}
func Fetch1(i int) (m.Location, error) {
	location, err1 := t.GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + strconv.Itoa(i))

	return location, err1
}
