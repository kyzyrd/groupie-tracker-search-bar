package service

import (
	"strconv"
	"strings"

	"groupie-tracker/internal/models"
)

func ApplyFilters(bands []models.Band, f models.FilterState) []models.Band {
	var filtered []models.Band

	for _, b := range bands {
		if f.CreationDateMin != 0 || f.CreationDateMax != 0 {
			if b.CreationDate < f.CreationDateMin || b.CreationDate > f.CreationDateMax {
				continue
			}
		}

		if f.FirstAlbumMin != 0 || f.FirstAlbumMax != 0 {
			albumYear := ParseYear(b.FirstAlbum)
			if albumYear < f.FirstAlbumMin || albumYear > f.FirstAlbumMax {
				continue
			}
		}

		if len(f.Members) > 0 {
			if !containsInt(f.Members, len(b.Members)) {
				continue
			}
		}

		if len(f.Locations) > 0 {
			if !matchLocations(b.Locations, f.Locations) {
				continue
			}
		}

		filtered = append(filtered, b)
	}

	return filtered
}

func ParseYear(dateStr string) int {
	parts := strings.Split(dateStr, "-")
	if len(parts) == 0 {
		return 0
	}
	year, _ := strconv.Atoi(parts[len(parts)-1])
	return year
}

func FormatLocation(loc string) string {
	res := strings.ReplaceAll(loc, "-", ", ")
	res = strings.ReplaceAll(res, "_", " ")
	return strings.Title(res)
}

func containsInt(slice []int, val int) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func matchLocations(bandLocs []string, filterLocs []string) bool {
	for _, filter := range filterLocs {
		filterLower := strings.ToLower(filter)
		for _, loc := range bandLocs {
			if strings.Contains(strings.ToLower(loc), filterLower) {
				return true
			}
		}
	}
	return false
}
