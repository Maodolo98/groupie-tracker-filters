package getters

import (
	s "gp/structure"
	"strconv"
	"strings"
	"sync"
)

// PerformSearch effectue une recherche sur les artistes, membres, emplacements, dates, etc.
func PerformSearch(query string) ([]s.SearchResult, error) {
	var searchResults []s.SearchResult

	// Supposons que vos données soient stockées dans une variable globale appelée "objetMap"

	// Recherche dans les noms d'artistes
	artists, err := GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, err
	}

	// Recherche des emplacements pour tous les artistes
	var locationsMap = make(map[int][]string)
	var locationsMutex sync.Mutex

	var wg sync.WaitGroup
	for _, artist := range artists {
		wg.Add(1)
		go func(art s.Artist) {
			defer wg.Done()

			locations, err := GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + strconv.Itoa(art.Id))
			if err == nil {
				locationsMutex.Lock()
				locationsMap[art.Id] = locations.Locations
				locationsMutex.Unlock()
			}
		}(artist)
	}

	wg.Wait()

	// Utilisez la carte des emplacements pour effectuer la recherche
	for _, artist := range artists {
		locationsMutex.Lock()
		locations, exists := locationsMap[artist.Id]
		locationsMutex.Unlock()

		if exists {
			for i := 0; i < len(locations); i++ {
				if containsIgnoreCase(locations[i], query) {
					addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members, Loc: locations})
				}
			}
		}

		if containsIgnoreCase(artist.Name, query) ||
			containsIgnoreCase(strconv.Itoa(artist.CreationDate), query) ||
			containsIgnoreCase(artist.FirstAlbum, query) {

			addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members, Loc: locations})
		}

		// Recherche dans les membres
		for _, member := range artist.Members {
			if containsIgnoreCase(member, query) {
				addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members, Loc: locations})
			}
		}
	}
	// Ajoutez d'autres logiques de recherche pour les emplacements, dates, etc.

	return searchResults, nil
}

func containsIgnoreCase(s, query string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(query))
}

func addResult(results *[]s.SearchResult, result s.SearchResult) {
	for _, existingResult := range *results {
		if existingResult.Name == result.Name {
			return
		}
	}

	*results = append(*results, result)
}
