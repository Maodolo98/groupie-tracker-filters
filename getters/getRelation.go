package getters

import (
	"encoding/json"
	m "gp/structure"
)

// GetRelations récupère les données de relations à partir de l'URL spécifiée.
func GetRelation(relationURL string) (m.Relation, error) {
	// Récupérer les données brutes des relations
	var relations m.Relation
	relationData, err := FetchData(relationURL)
	if err != nil {
		return relations, err
	}

	// Désérialiser les données JSON en un objet Relation
	if err := json.Unmarshal(relationData, &relations); err != nil {
		return relations, err
	}

	// Retourner la relation
	return relations, nil
}
