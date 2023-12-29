package getters

import (
	"encoding/json"
	m "gp/structure"
)

// GetLocations récupère les données des lieux à partir de l'URL spécifiée.
func GetLocation(locationsURL string) (m.Location, error) {
	// Récupérer les données brutes des lieux
	var locations m.Location
	locationsData, err := FetchData(locationsURL)
	if err != nil {
		return locations, err
	}

	// Désérialiser les données JSON en un objet Location
	if err := json.Unmarshal(locationsData, &locations); err != nil {
		return locations, err
	}

	// Retourner le lieu
	return locations, nil
}
