package masterhandler

import (
	"fmt"
	"net/http"
	"strings"
	"text/template"

	"groupie-tracker/internal/utils"
)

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

	// band, found := h._base[bandName]
	band, found := h.getBandByName(bandName)
	if !found {
		h.error(w, http.StatusNotFound, "Band not found")
		return
	}

	// html, err := createCard_newVersion(band)
	html, err := h.createCard(*band)
	if err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
		return
	}

	fmt.Fprint(w, html)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) getBandByName(name string) (*utils.Band, bool) {
	for _, artist := range h._artists {
		if artist.Name == name {
			band := &utils.Band{
				ID:             artist.ID,
				Image:          artist.Image,
				Name:           artist.Name,
				Members:        artist.Members,
				CreationDate:   artist.CreationDate,
				FirstAlbum:     artist.FirstAlbum,
				Locations:      h._locations[artist.ID],
				ConcertDates:   h._dates[artist.ID],
				DatesLocations: h._relations[artist.ID],
			}
			return band, true
		}
	}
	return nil, false
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) createCard_newVersion(band utils.Band) (string, error) {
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

	html := strings.ReplaceAll(h._templates["bandcard.html"], "{{ .Name }}", band.Name)
	html = strings.ReplaceAll(html, "{{ .Image }}", band.Name)
	html = strings.ReplaceAll(html, "{{ .Members }}", members)
	html = strings.ReplaceAll(html, "{{ .CreationDate }}", fmt.Sprint(band.CreationDate))
	html = strings.ReplaceAll(html, "{{ .FirstAlbum }}", band.FirstAlbum)
	html = strings.ReplaceAll(html, "{{ .DatesLocations }}", datesLocations)

	return html, nil
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) createCard(band utils.Band) (string, error) {
	tmpl, err := template.New("bandcard.html").Funcs(template.FuncMap{
		"join":        strings.Join,
		"formatDates": formatDatesLocations,
	}).Parse(h._templates["bandcard.html"])
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	err = tmpl.Execute(&builder, band)
	if err != nil {
		return "", err
	}

	return builder.String(), nil
}

// --------------------------------------------------------------------------------------|

func formatDatesLocations(dl map[string][]string) string {
	var result []string
	// re := regexp.MustCompile(`[-_]+`)
	// result := re.ReplaceAllString(name, " ")
	for loc, dates := range dl {
		if len(dates) == 0 {
			continue
		}
		result = append(result, fmt.Sprintf("%s: %s", loc, strings.Join(dates, ", ")))
	}

	return strings.Join(result, "; ")
}
