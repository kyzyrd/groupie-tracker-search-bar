package masterhandler

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"groupie-tracker/internal/utils"
)

// --------------------------------------------------------------------------------------|

type (
	MasterHandler  = *_MasterHandler
	_MasterHandler struct {
		_htmls     map[string]string
		_artists   []utils.Artist
		_locations map[int][]string
		_dates     map[int][]string
		_relations map[int]map[string][]string
	}
)

// --------------------------------------------------------------------------------------|

func CreateNewMasterHandler(templatePath string) (MasterHandler, error) {
	if !strings.HasSuffix(templatePath, "/") {
		templatePath += "/"
	}

	handler := &_MasterHandler{
		_htmls:     make(map[string]string),
		_locations: make(map[int][]string),
		_dates:     make(map[int][]string),
		_relations: make(map[int]map[string][]string),
	}

	// Загружаем все HTML-шаблоны
	templates, err := os.ReadDir(templatePath)
	if err != nil {
		return nil, err
	}
	for _, template := range templates {
		if template.IsDir() {
			continue
		}
		data, err := os.ReadFile(templatePath + template.Name())
		if err != nil {
			return nil, err
		}
		handler._htmls[template.Name()] = string(data)
	}

	if err := handler.RefreshData(); err != nil {
		return nil, err
	}

	return handler, nil
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) createPreviewCard(img, name string) string {
	res := strings.ReplaceAll(h._htmls["previewcard.html"], "{{ .Image }}", img)
	res = strings.ReplaceAll(res, "{{ .BandName }}", name)
	return res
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

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) createCard(band utils.Band) (string, error) {
	tmpl, err := template.New("bandcard.html").Funcs(template.FuncMap{
		"join":        strings.Join,
		"formatDates": formatDatesLocations,
	}).Parse(h._htmls["bandcard.html"])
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

func (h *_MasterHandler) Home(w http.ResponseWriter, r *http.Request) {
	var previewCards string

	for _, band := range h._artists {
		previewCards += h.createPreviewCard(band.Image, band.Name) + "\n"
	}
	res := strings.ReplaceAll(h._htmls["index.html"], "{{ .BandPreviewCards }}", previewCards)
	fmt.Fprintf(w, "%v", res)
}

// --------------------------------------------------------------------------------------|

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

	band, found := h.getBandByName(bandName)
	if !found {
		h.error(w, http.StatusNotFound, "Band not found")
		return
	}

	html, err := h.createCard(*band)
	if err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
		log.Println("template error:", err)
		return
	}

	// w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) error(w http.ResponseWriter, errStatus int, desc string) {
	w.WriteHeader(errStatus)
	errStr := strconv.Itoa(errStatus)
	res := strings.ReplaceAll(h._htmls["error.html"], "{{ .Error }}", errStr)
	res = strings.ReplaceAll(res, "{{ .Description }}", desc)

	fmt.Fprintf(w, "%v", res)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) RefreshData() error {
	var artists []utils.Artist
	var locations utils.LocationsData
	var dates utils.DatesData
	var relations utils.RelationsData

	utils.GetAPI("https://groupietrackers.herokuapp.com/api/artists", &artists)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/locations", &locations)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/dates", &dates)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/relation", &relations)

	h._artists = artists

	h._locations = make(map[int][]string)
	for _, l := range locations.Index {
		h._locations[l.ID] = l.Locations
	}

	h._dates = make(map[int][]string)
	for _, d := range dates.Index {
		h._dates[d.ID] = d.Dates
	}

	h._relations = make(map[int]map[string][]string)
	for _, r := range relations.Index {
		h._relations[r.ID] = r.DatesLocations
	}

	return nil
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
