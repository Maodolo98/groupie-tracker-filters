// filter/filter.go
package filter

import (
	f "gp/structure"
	"strconv"
	"strings"
)

// ...

// FilterByCreationDate filtre les artistes par date de création
func FilterByCreationDate(artists []f.Artist, minDate, maxDate int) []f.Artist {
	var filteredArtists []f.Artist
	for _, artist := range artists {
		if artist.CreationDate >= minDate && artist.CreationDate <= maxDate {
			filteredArtists = append(filteredArtists, artist)
		}
	}
	return filteredArtists
}

// FilterByFirstAlbumDate filtre les artistes par date du premier album
func FilterByFirstAlbumDate(artists []f.Artist, minDate, maxDate int) []f.Artist {
	var filteredArtists []f.Artist
	for _, artist := range artists {
		// Obtenez l'année du premier album à partir de la chaîne
		year, err := extractYear(artist.FirstAlbum)
		if err != nil {
			// Gestion des erreurs, peut-être ignorer cet artiste ou faire autre chose
			continue
		}

		// Filtrez les artistes en fonction de l'année du premier album
		if year >= minDate && year <= maxDate {
			filteredArtists = append(filteredArtists, artist)
		}
	}
	return filteredArtists
}

// FilterByMemberCount filtre les artistes par nombre de membres
func FilterByMemberCount(artists []f.Artist, minMembers, maxMembers int) []f.Artist {
	var filteredArtists []f.Artist
	for _, artist := range artists {
		memberCount := len(artist.Members)
		if memberCount >= minMembers && memberCount <= maxMembers {
			filteredArtists = append(filteredArtists, artist)
		}
	}
	return filteredArtists
}

// FilterByLocation filtre les artistes par lieux de concerts
func FilterByLocation(artists []f.Artist, location string) []f.Artist {
	var filteredArtists []f.Artist
	for _, artist := range artists {
		// Filtrez les artistes en fonction des lieux de concerts
		if containsLocation(f.SearchResult.Loc, location) {
			filteredArtists = append(filteredArtists, artist)
		}
	}
	return filteredArtists
}

// containsLocation vérifie si le lieu spécifié est présent dans la liste des lieux de concerts de l'artiste
func containsLocation(locations []string, location string) bool {
	for _, loc := range locations {
		if containsIgnoreCase(loc, location) {
			return true
		}
	}
	return false
}

// containsIgnoreCase vérifie si la sous-chaîne est présente dans la chaîne, sans tenir compte de la casse
func containsIgnoreCase(s string, query string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(query))
}

// extractYear extrait l'année à partir d'une chaîne de date (formaté en YYYY ou YYYY-MM-DD)
func extractYear(dateString string) (int, error) {
	dateParts := strings.Split(dateString, "-")
	yearPart := dateParts[0]
	return strconv.Atoi(yearPart)
}
