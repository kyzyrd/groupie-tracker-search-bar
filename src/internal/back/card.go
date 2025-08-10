package back

import (
	"fmt"
	"net/http"
	"strings"

	"groupie-tracker/internal/utils"
)

// ---------------------------------------------------------------------------------------|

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

	html, err := h.createCard(band)
	if err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
		return
	}

	fmt.Fprint(w, html)
}

// ---------------------------------------------------------------------------------------|

func (h *_Back) createCard(band utils.Band) (string, error) {
	var members, locations, dates, datesLocations, tmpDates string

	for _, member := range band.Members {
		members += "<li>" + member + "</li>"
	}

	for _, location := range band.Locations {
		locations += "<li>" + location + "</li>"
	}

	for _, date := range band.ConcertDates {
		dates += "<li>" + date + "</li>"
	}

	for location, datesList := range band.DatesLocations {
		tmpDates = ""
		for _, date := range datesList {
			tmpDates += "<p>" + date + "</p>"
		}
		datesLocations += "<div class=\"concert-card\">"
		datesLocations += "<h4>" + location + "</h4>" + tmpDates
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
	html = strings.ReplaceAll(html, "{{ .Locations }}", locations)
	html = strings.ReplaceAll(html, "{{ .Dates }}", dates)
	html = strings.ReplaceAll(html, "{{ .DatesLocations }}", datesLocations)

	return html, nil
}
