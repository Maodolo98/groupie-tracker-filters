package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetInApi(art API) (API, error) {
	reponse, error := http.Get("https://groupietrackers.herokuapp.com/api")

	if error != nil {
		fmt.Println("erreur lors de la récupèration des données dans l'api", error)
		return art, error
	}

	defer reponse.Body.Close()

	error2 := json.NewDecoder(reponse.Body).Decode(&art)

	if error2 != nil {
		fmt.Println("erreur lors de la récupèration des données dans l'api", error)
		return art, error2
	}
	return art, nil
}

func GetArtiste(link string) ([]byte, error) {

	fmt.Println(link)
	reponse, error := http.Get(string(link))

	if error != nil {
		fmt.Println("erreur lors de la récupèration des données dans l'api 2222", error)
		return nil, error
	}

	defer reponse.Body.Close()

	data, er := io.ReadAll(reponse.Body)

	if er != nil {
		fmt.Println("ERREUR LORS DE LA RECUPRATION")
		return nil, er
	}
	return data, nil
}

func FetchArtiste(link string) ([]Artists, error) {
	var art []Artists
	artistData, error := GetArtiste(link)
	if error != nil {
		return art, error
	}

	error2 := json.Unmarshal(artistData, &art)

	if error2 != nil {
		fmt.Println("erreur lors du decodage json des atistes")
		return art, error2
	}

	return art, nil
}

func FetchLocation(link string) (Locations, error) {
	var location Locations

	artistData, errorb := GetArtiste(link)
	if errorb != nil {
		return location, errorb
	}

	error2 := json.Unmarshal(artistData, &location)

	if error2 != nil {
		fmt.Println("erreur lors du decodage json des Locations")
		return location, error2
	}

	return location, nil
}

func FetchConcertDate(link string) (ConcertDate, error) {
	var concert ConcertDate

	artistData, errorc := GetArtiste(link)
	if errorc != nil {
		return concert, errorc
	}

	error2 := json.Unmarshal(artistData, &concert)

	if error2 != nil {
		fmt.Println("erreur lors du decodage json des Dates")
		return concert, error2
	}

	return concert, nil
}

func FetchRelations(link string) (Relations, error) {
	var relat Relations

	artistData, errord := GetArtiste(link)
	if errord != nil {
		return relat, errord
	}

	error2 := json.Unmarshal(artistData, &relat)

	if error2 != nil {
		fmt.Println("erreur lors du decodage json des Relations")
		return relat, error2
	}

	return relat, nil
}
