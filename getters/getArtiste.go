package getters

import (
	"encoding/json"
	m "gp/structure"
)

func GetArtiste(artistsURL string) ([]m.Artist, error) {
	artistsData, err := FetchData(artistsURL)
	if err != nil {
		return nil, err

	}

	// Traitez les données des artistes
	var artists []m.Artist
	if err := json.Unmarshal(artistsData, &artists); err != nil {
		return nil, err
	}
	return artists, nil
}
