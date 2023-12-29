package getters

import (
	"encoding/json"
	m "gp/structure"
)

// GetDates récupère les données des dates à partir de l'URL spécifiée.
func GetDate(datesURL string) (m.Date, error) {
	// Récupérer les données brutes des dates
	var dates m.Date
	datesData, err := FetchData(datesURL)
	if err != nil {
		return dates, err
	}

	// Désérialiser les données JSON en un objet Date
	if err := json.Unmarshal(datesData, &dates); err != nil {
		return dates, err
	}

	// Retourner la date
	return dates, nil
}
