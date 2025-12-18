package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"groupie-tracker/internal/models"
)

func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.error(w, http.StatusNotFound, "Page not found")
		return
	}

	allBands := h.service.GetBands()
	tmpl, err := h.service.GetTemplates()
	if err != nil {
		h.error(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	filters := h.parseFilters(r)

	filteredBands := h.applyFilters(allBands, filters)

	minCD, maxCD, minAD, maxAD := getMinMaxDates(allBands)

	data := models.PageData{
		Bands:           filteredBands,
		Locations:       h.extractUniqueLocations(allBands),
		MinCreationDate: minCD,
		MaxCreationDate: maxCD,
		MinAlbumDate:    minAD,
		MaxAlbumDate:    maxAD,
		Filters:         filters,
		BrowserSrc:      h.browserSrc,
	}

	if err := tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		h.error(w, http.StatusInternalServerError, "Render error")
	}
}

func (h *Handlers) parseFilters(r *http.Request) models.FilterState {
	query := r.URL.Query()

	membersRaw := query["members"]
	members := []int{}
	for _, m := range membersRaw {
		if val, err := strconv.Atoi(m); err == nil {
			members = append(members, val)
		}
	}

	return models.FilterState{
		CreationDateMin: getIntParam(query.Get("creationDateMin"), 0),
		CreationDateMax: getIntParam(query.Get("creationDateMax"), 3000),
		FirstAlbumMin:   getIntParam(query.Get("firstAlbumMin"), 0),
		FirstAlbumMax:   getIntParam(query.Get("firstAlbumMax"), 3000),
		Members:         members,
		Locations:       query["locations"],
	}
}

func (h *Handlers) applyFilters(bands []models.Band, f models.FilterState) []models.Band {
	var filtered []models.Band

	for _, b := range bands {
		if b.CreationDate < f.CreationDateMin || b.CreationDate > f.CreationDateMax {
			continue
		}

		albumYear := parseYear(b.FirstAlbum)
		if albumYear < f.FirstAlbumMin || albumYear > f.FirstAlbumMax {
			continue
		}

		if len(f.Members) > 0 {
			match := false
			for _, m := range f.Members {
				if len(b.Members) == m {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		if len(f.Locations) > 0 {
			match := false
			for _, locFilter := range f.Locations {
				for _, bandLoc := range b.Locations {
					if strings.Contains(strings.ToLower(bandLoc), strings.ToLower(locFilter)) {
						match = true
						break
					}
				}
			}
			if !match {
				continue
			}
		}

		filtered = append(filtered, b)
	}

	return filtered
}

func getIntParam(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

func parseYear(date string) int {
	parts := strings.Split(date, "-")
	if len(parts) > 0 {
		year, _ := strconv.Atoi(parts[len(parts)-1])
		return year
	}
	return 0
}

func (h *Handlers) extractUniqueLocations(bands []models.Band) []string {
	unique := make(map[string]bool)
	for _, b := range bands {
		for _, l := range b.Locations {
			unique[l] = true
		}
	}
	var res []string
	for k := range unique {
		res = append(res, k)
	}
	return res
}

func getMinMaxDates(bands []models.Band) (minCD, maxCD, minAD, maxAD int) {
	minCD, minAD = 3000, 3000
	for _, b := range bands {
		if b.CreationDate < minCD {
			minCD = b.CreationDate
		}
		if b.CreationDate > maxCD {
			maxCD = b.CreationDate
		}
		ay := parseYear(b.FirstAlbum)
		if ay < minAD {
			minAD = ay
		}
		if ay > maxAD {
			maxAD = ay
		}
	}
	return
}
