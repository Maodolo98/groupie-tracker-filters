package getters

import (
	"encoding/json"
	m "gp/structure"
)

func GetRelation(relationURL string) (m.Relation, error) {
	var relations m.Relation
	relationData, err := FetchData(relationURL)
	if err != nil {
		return relations, err
	}

	// Traitez les données des artistes
	if err := json.Unmarshal(relationData, &relations); err != nil {
		return relations, err
	}
	return relations, nil
}
