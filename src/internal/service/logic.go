package service

import (
	"strings"
	"time"

	"groupie-tracker/internal/models"
)

func FormatLocation(s string) string {
	r := strings.NewReplacer("_", " ", "-", ", ")
	s = r.Replace(s)

	acronyms := map[string]bool{
		"usa": true,
		"uk":  true,
		"uae": true,
	}

	words := strings.Fields(s)
	for i, w := range words {
		lowerW := strings.ToLower(w)
		if acronyms[lowerW] {
			words[i] = strings.ToUpper(w)
		} else if len(w) > 0 {
			words[i] = strings.ToUpper(string(w[0])) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

func (r *Refresher) GetFilterBounds() (minC, maxC, minA, maxA int) {
	bands := r.GetBands()

	currentYear := time.Now().Year()
	if len(bands) == 0 {
		return 1900, currentYear, 1900, currentYear
	}

	firstAlbumYear := parseYear(bands[0].FirstAlbum)
	minC, maxC = bands[0].CreationDate, bands[0].CreationDate
	minA, maxA = firstAlbumYear, firstAlbumYear

	for _, b := range bands {
		if b.CreationDate < minC {
			minC = b.CreationDate
		}
		if b.CreationDate > maxC {
			maxC = b.CreationDate
		}

		albumYear := parseYear(b.FirstAlbum)
		if albumYear > 0 {
			if albumYear < minA || minA == 0 {
				minA = albumYear
			}
			if albumYear > maxA {
				maxA = albumYear
			}
		}
	}
	return
}

func ApplyFilters(bands []*models.Band, f models.FilterState) []*models.Band {
	var filtered []*models.Band
	for _, b := range bands {
		if b.CreationDate < f.CreationDateMin || b.CreationDate > f.CreationDateMax {
			continue
		}

		albumYear := parseYear(b.FirstAlbum)
		if albumYear < f.AlbumDateMin || albumYear > f.AlbumDateMax {
			continue
		}

		if len(f.Members) > 0 && !contains(f.Members, len(b.Members)) {
			continue
		}

		if len(f.Locations) > 0 && !matchLocations(b.Locations, f.Locations) {
			continue
		}

		filtered = append(filtered, b)
	}
	return filtered
}

func parseYear(dateStr string) int {
	t, err := time.Parse("02-01-2006", dateStr)
	if err != nil {
		return 0
	}
	return t.Year()
}

func contains(slice []int, val int) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func matchLocations(bandLocs, filterLocs []string) bool {
	for _, f := range filterLocs {
		found := false
		for _, bl := range bandLocs {
			if strings.Contains(strings.ToLower(bl), strings.ToLower(f)) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
