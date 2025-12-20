package service

import (
	"sort"
	"strings"
	"time"

	"groupie-tracker/internal/models"
)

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

//--------------------------------------------------------------------------------------|

func parseYear(dateStr string) int {
	formats := []string{"02-01-2006", "2006-01-02", "02.01.2006"}
	for _, f := range formats {
		if t, err := time.Parse(f, dateStr); err == nil {
			return t.Year()
		}
	}
	return 0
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

//--------------------------------------------------------------------------------------|

func (r *Refresher) ComputeBounds(bands []*models.Band) models.PageData {
	if len(bands) == 0 {
		return models.PageData{}
	}

	locMap := make(map[string]bool)
	maxMem := 0
	minC, maxC := bands[0].CreationDate, bands[0].CreationDate
	minA, maxA := parseYear(bands[0].FirstAlbum), parseYear(bands[0].FirstAlbum)

	for _, b := range bands {
		if b.CreationDate < minC {
			minC = b.CreationDate
		}
		if b.CreationDate > maxC {
			maxC = b.CreationDate
		}

		aYear := parseYear(b.FirstAlbum)
		if aYear > 0 {
			if aYear < minA || minA == 0 {
				minA = aYear
			}
			if aYear > maxA {
				maxA = aYear
			}
		}

		if len(b.Members) > maxMem {
			maxMem = len(b.Members)
		}
		for _, loc := range b.Locations {
			locMap[loc] = true
		}
	}

	mOpts := make([]int, maxMem)
	for i := 0; i < maxMem; i++ {
		mOpts[i] = i + 1
	}

	locOpts := make([]string, 0, len(locMap))
	for loc := range locMap {
		locOpts = append(locOpts, loc)
	}
	sort.Strings(locOpts)

	return models.PageData{
		MinCreationDate: minC, MaxCreationDate: maxC,
		MinAlbumDate: minA, MaxAlbumDate: maxA,
		MemberOptions:   mOpts,
		LocationOptions: locOpts,
	}
}
