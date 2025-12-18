package service

import (
	"strings"
	"time"

	"groupie-tracker/internal/models"
)

func ApplyFilters(bands []*models.Band, f models.FilterState) []*models.Band {
	var filtered []*models.Band
	for _, b := range bands {
		if b.CreationDate < f.CreationDateMin || b.CreationDate > f.CreationDateMax {
			continue
		}

		albumYear := ParseYear(b.FirstAlbum)
		if albumYear < f.Min || albumYear > f.Max {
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

func ParseYear(dateStr string) int {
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
