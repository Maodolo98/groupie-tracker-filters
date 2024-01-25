package getters

import (
	"encoding/json"
	m "gp/structure"
)

func GetLocation(locationsURL string) (m.Location, error) {
	var locations m.Location
	locationsData, err := FetchData(locationsURL)
	if err != nil {
		return locations, err
	}

	// Traitez les données des artistes
	if err := json.Unmarshal(locationsData, &locations); err != nil {
		return locations, err
	}
	return locations, nil
}
