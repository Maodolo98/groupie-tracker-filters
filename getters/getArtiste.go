package getters

import (
	"encoding/json"
	m "gp/structure"
)

// GetArtistes récupère les données des artistes à partir de l'URL spécifiée.
func GetArtiste(artistsURL string) ([]m.Artist, error) {
	// Récupérer les données brutes des artistes
	artistsData, err := FetchData(artistsURL)
	if err != nil {
		return nil, err
	}

	// Désérialiser les données JSON en une liste d'objets Artist
	var artists []m.Artist
	if err := json.Unmarshal(artistsData, &artists); err != nil {
		return nil, err
	}

	// Retourner la liste d'artistes
	return artists, nil
}
