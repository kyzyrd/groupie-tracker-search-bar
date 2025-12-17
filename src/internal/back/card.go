package back

import (
	"fmt"
	"net/http"
	"net/url"

	"groupie-tracker/internal/utils"
)

//--------------------------------------------------------------------------------------|

func generateGoogleMapsSearchURL(bandName string, coords map[string]utils.Coordinate) string {
	if len(coords) == 0 {
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%s", url.QueryEscape(bandName))
	}

	for _, coord := range coords {
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%f,%f", coord.Lat, coord.Lon)
	}
	return ""
}

//--------------------------------------------------------------------------------------|

func (h *_Back) Card(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery == "" {
		h.error(w, http.StatusNotFound, "Unknown group")
		return
	}

	bandName := r.FormValue("bandName")
	if bandName == "" {
		h.error(w, http.StatusBadRequest, "Bad Request")
		return
	}

	band, err := h.getBand(bandName)
	if err != nil {
		h.error(w, http.StatusNotFound, "Band not found")
		return
	}

	for _, loc := range band.Locations {
		if _, exists := band.Coordinates[loc]; !exists {
			lat, lon, _ := utils.GeocodeLocation(loc)
			band.Coordinates[loc] = utils.Coordinate{Lat: lat, Lon: lon}
		}
	}

	templateData := struct {
		utils.Band
		GoogleMapsURL string
		BrowserSrc    string
	}{
		Band:          band,
		GoogleMapsURL: generateGoogleMapsSearchURL(bandName, band.Coordinates),
		BrowserSrc:    "/static/",
	}

	if err := h.executeTemplate(w, "bandcard.html", templateData); err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
	}
}
