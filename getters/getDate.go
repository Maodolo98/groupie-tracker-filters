package getters

import (
	"encoding/json"
	m "gp/structure"
)

func GetDate(datesURL string) (m.Date, error) {
	var dates m.Date
	datesData, err := FetchData(datesURL)
	if err != nil {
		return dates, err
	}

	// Traitez les données des artistes
	if err := json.Unmarshal(datesData, &dates); err != nil {
		return dates, err
	}
	return dates, nil
}
