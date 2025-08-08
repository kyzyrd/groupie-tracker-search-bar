package masterhandler

import (
	"fmt"
	"net/http"
	"strings"

	"groupie-tracker/internal/utils"
)

// ---------------------------------------------------------------------------------------|

func (h *_MasterHandler) Card(w http.ResponseWriter, r *http.Request) {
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

	html, err := h.createCard(band)
	if err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
		return
	}

	fmt.Fprint(w, html)
}

// ---------------------------------------------------------------------------------------|

func (h *_MasterHandler) createCard(band utils.Band) (string, error) {
	var members, datesLocations, dates string

	for _, member := range band.Members {
		members += "<li>" + member + "</li>"
	}

	for location, datesList := range band.DatesLocations {
		dates = ""
		for _, date := range datesList {
			dates += "<p>" + date + "</p>"
		}
		datesLocations += "<div class=\"concert-card\">"
		datesLocations += "<h4>" + location + "</h4>" + dates
		datesLocations += "</div>"
	}

	html, err := h.getTemplate("bandcard.html")
	if err != nil {
		return "", err
	}

	html = strings.ReplaceAll(html, "{{ .Name }}", band.Name)
	html = strings.ReplaceAll(html, "{{ .Image }}", band.Image)
	html = strings.ReplaceAll(html, "{{ .Members }}", members)
	html = strings.ReplaceAll(html, "{{ .CreationDate }}", fmt.Sprint(band.CreationDate))
	html = strings.ReplaceAll(html, "{{ .FirstAlbum }}", band.FirstAlbum)
	html = strings.ReplaceAll(html, "{{ .DatesLocations }}", datesLocations)

	return html, nil
}
