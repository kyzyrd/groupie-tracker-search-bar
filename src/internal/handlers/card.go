package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"groupie-tracker/internal/models"
)

func (h *Handlers) Card(w http.ResponseWriter, r *http.Request) {
	bandName := r.URL.Query().Get("bandName")
	if bandName == "" {
		h.error(w, http.StatusBadRequest, "Band name is required")
		return
	}

	allBands := h.service.GetBands()
	tmpl, err := h.service.GetTemplates()
	if err != nil {
		h.error(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	var targetBand *models.Band
	for i := range allBands {
		if allBands[i].Name == bandName {
			targetBand = &allBands[i]
			break
		}
	}

	if targetBand == nil {
		h.error(w, http.StatusNotFound, "Band not found")
		return
	}

	mapURL := h.generateYandexMapURL(targetBand.Coordinates)

	data := struct {
		models.Band
		MapURL     string
		BrowserSrc string
	}{
		Band:       *targetBand,
		MapURL:     mapURL,
		BrowserSrc: h.browserSrc,
	}

	if err := tmpl.ExecuteTemplate(w, "bandcard.html", data); err != nil {
		h.error(w, http.StatusInternalServerError, "Render error")
	}
}

func (h *Handlers) generateYandexMapURL(coords map[string]models.Coordinate) string {
	if len(coords) == 0 {
		return ""
	}

	baseURL := "https://static-maps.yandex.ru/1.x/?l=map&pt="

	var points []string
	for _, c := range coords {
		points = append(points, fmt.Sprintf("%f,%f,pm2rdm", c.Lon, c.Lat))
	}

	return baseURL + strings.Join(points, "~")
}
