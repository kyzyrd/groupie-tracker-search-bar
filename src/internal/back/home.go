package back

import (
	"fmt"
	"groupie-tracker/internal/utils"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

func (h *_Back) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.error(w, http.StatusNotFound, "Page not found")
		return
	}

	if err := h._refresher.UpdateBase(); err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to update band list CHECK")
		return
	}

	h._mBase.Lock()
	defer h._mBase.Unlock()

	// 1. Collect Metadata
	allBands, pageData := collectMetadata(h._base)

	// 2. Parse Filters
	filters := parseFilterState(r, pageData.MinCreationDate, pageData.MaxCreationDate, pageData.MinAlbumDate, pageData.MaxAlbumDate)

	// 3. Apply Filters
	filteredBands := applyFilters(allBands, filters)

	// Update pageData with filtered bands and selected filters
	pageData.Bands = filteredBands
	pageData.Filters = filters

	if err := h.executeTemplate(w, "index.html", pageData); err != nil {
		fmt.Println("Home Template Error:", err)
		h.error(w, http.StatusInternalServerError, "Failed to render template")
	}
}

//--------------------------------------------------------------------------------------|

func collectMetadata(base utils.Base) ([]utils.Band, utils.PageData) {
	var allBands []utils.Band
	locationsSet := make(map[string]bool)
	minCreation, maxCreation := 3000, 0
	minAlbum, maxAlbum := 3000, 0

	for _, band := range base {
		allBands = append(allBands, band)

		for _, loc := range band.Locations {
			locationsSet[loc] = true
			parts := strings.Split(loc, "-")
			for i := 1; i < len(parts); i++ {
				locationsSet[strings.Join(parts[i:], "-")] = true
			}
		}

		if band.CreationDate < minCreation {
			minCreation = band.CreationDate
		}
		if band.CreationDate > maxCreation {
			maxCreation = band.CreationDate
		}

		albumYear := utils.ParseYear(band.FirstAlbum)
		if albumYear < minAlbum {
			minAlbum = albumYear
		}
		if albumYear > maxAlbum {
			maxAlbum = albumYear
		}
	}

	var locations []string
	for loc := range locationsSet {
		locations = append(locations, loc)
	}
	sort.Strings(locations)

	return allBands, utils.PageData{
		Locations:       locations,
		MinCreationDate: minCreation,
		MaxCreationDate: maxCreation,
		MinAlbumDate:    minAlbum,
		MaxAlbumDate:    maxAlbum,
	}
}

//--------------------------------------------------------------------------------------|

func parseFilterState(r *http.Request, minC, maxC, minA, maxA int) utils.FilterState {
	q := r.URL.Query()
	atoi := func(s string, def int) int {
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
		return def
	}

	filters := utils.FilterState{
		CreationDateMin: atoi(q.Get("creation_min"), minC),
		CreationDateMax: atoi(q.Get("creation_max"), maxC),
		FirstAlbumMin:   atoi(q.Get("album_min"), minA),
		FirstAlbumMax:   atoi(q.Get("album_max"), maxA),
		Locations:       q["locations"],
	}

	if memberParams, ok := q["members"]; ok {
		for _, m := range memberParams {
			if v, err := strconv.Atoi(m); err == nil {
				filters.Members = append(filters.Members, v)
			}
		}
	}
	return filters
}

//--------------------------------------------------------------------------------------|

func applyFilters(allBands []utils.Band, filters utils.FilterState) []utils.Band {
	var filteredBands []utils.Band

	for _, band := range allBands {
		if band.CreationDate < filters.CreationDateMin || band.CreationDate > filters.CreationDateMax {
			continue
		}

		albumYear := utils.ParseYear(band.FirstAlbum)
		if albumYear < filters.FirstAlbumMin || albumYear > filters.FirstAlbumMax {
			continue
		}

		if len(filters.Members) > 0 {
			match := false
			count := len(band.Members)
			for _, m := range filters.Members {
				if count == m {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		if len(filters.Locations) > 0 {
			match := false
			for _, bandLoc := range band.Locations {
				for _, filterLoc := range filters.Locations {
					if strings.Contains(strings.ToLower(bandLoc), strings.ToLower(filterLoc)) {
						match = true
						break
					}
				}
				if match {
					break
				}
			}
			if !match {
				continue
			}
		}

		filteredBands = append(filteredBands, band)
	}

	sort.Slice(filteredBands, func(i, j int) bool {
		return filteredBands[i].ID < filteredBands[j].ID
	})

	return filteredBands
}
