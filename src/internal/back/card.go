package back

import (
	"fmt"
	"net/http"
	"strings"

	"groupie-tracker/internal/utils"
)

//--------------------------------------------------------------------------------------|

func generateStaticMapURL(coords map[string]utils.Coordinate) string {
	if len(coords) == 0 {
		return ""
	}

	var points []string
	for _, coord := range coords {
		points = append(points, fmt.Sprintf("%f,%f,pm2rdm", coord.Lon, coord.Lat))
	}

	ptParam := strings.Join(points, "~")

	return fmt.Sprintf("https://static-maps.yandex.ru/1.x/?l=map&lang=en_US&pt=%s", ptParam)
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

	utils.PrepareBandData(&band)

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
		GoogleMapsURL: generateStaticMapURL(band.Coordinates),
		BrowserSrc:    "/static/",
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.executeTemplate(w, "bandcard.html", templateData); err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
	}
}
