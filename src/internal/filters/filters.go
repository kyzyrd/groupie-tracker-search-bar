package filters

import (
	"groupie-tracker/internal/models"
	"strings"
	"time"
)

//--------------------------------------------------------------------------------------|

func ParseYear(dateStr string) int {
	t, err := time.Parse("02-01-2006", dateStr)
	if err != nil {
		return 0
	}
	return t.Year()
}

//--------------------------------------------------------------------------------------|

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

//--------------------------------------------------------------------------------------|

func ApplyFilters(bands []*models.Band, f models.FilterState) []*models.Band {
	var filtered []*models.Band
	for _, b := range bands {
		if f.CreationDateMax != 0 {
			if b.CreationDate < f.CreationDateMin || b.CreationDate > f.CreationDateMax {
				continue
			}
		}

		albumYear := ParseYear(b.FirstAlbum)
		if f.AlbumDateMax != 0 && albumYear != 0 {
			if albumYear < f.AlbumDateMin || albumYear > f.AlbumDateMax {
				continue
			}
		} else if f.AlbumDateMax != 0 && albumYear == 0 {
			continue
		}

		if len(f.Members) > 0 {
			if !contains(f.Members, len(b.Members)) {
				continue
			}
		}

		if len(f.Locations) > 0 && f.Locations[0] != "" {
			if !matchLocations(b.Locations, f.Locations) {
				continue
			}
		}

		filtered = append(filtered, b)
	}
	return filtered
}

//--------------------------------------------------------------------------------------|

func contains(slice []int, val int) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

//--------------------------------------------------------------------------------------|

func matchLocations(bandLocs, filterLocs []string) bool {
	for _, f := range filterLocs {
		if f == "" {
			continue
		}
		for _, bl := range bandLocs {
			if strings.Contains(strings.ToLower(bl), strings.ToLower(f)) {
				return true
			}
		}
	}
	return false
}
