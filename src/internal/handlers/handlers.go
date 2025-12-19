package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"groupie-tracker/internal/models"
	"groupie-tracker/internal/service"
)

type Handlers struct {
	service      *service.Refresher
	tmpl         map[string]*template.Template
	staticPrefix string
}

func New(s *service.Refresher, tmplPath, staticPrefix string) *Handlers {
	layout := filepath.Join(tmplPath, "layout.html")

	configs := map[string][]string{
		"home":  {layout, filepath.Join(tmplPath, "index.html"), filepath.Join(tmplPath, "previewcard.html")},
		"band":  {layout, filepath.Join(tmplPath, "bandcard.html")},
		"error": {layout, filepath.Join(tmplPath, "error.html")},
	}

	parsed := make(map[string]*template.Template)
	for name, files := range configs {
		t, err := template.ParseFiles(files...)
		if err != nil {
			log.Fatalf("Failed to parse %s templates: %v", name, err)
		}
		parsed[name] = t
	}

	return &Handlers{
		service:      s,
		tmpl:         parsed,
		staticPrefix: staticPrefix,
	}
}

func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.Error(w, http.StatusNotFound, "Page not found")
		return
	}

	filters := h.parseFilters(r)
	allBands := h.service.GetBands()

	data := models.PageData{
		Bands:           service.ApplyFilters(allBands, filters),
		Filters:         filters,
		StaticPrefix:    h.staticPrefix,
		IsBandPage:      false,
		DataStatus:      "ok",
		MinCreationDate: 1950,
		MaxCreationDate: 2025,
		MemberOptions:   []int{1, 2, 3, 4, 5, 6, 7, 8},
	}

	h.render(w, "home", data)
}

func (h *Handlers) Card(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		h.Error(w, http.StatusBadRequest, "Invalid Band ID")
		return
	}

	band, err := h.service.GetBandByID(id)
	if err != nil {
		h.Error(w, http.StatusNotFound, "Band not found")
		return
	}

	data := struct {
		*models.Band
		IsBandPage      bool
		StaticPrefix    string
		MapURL          string
		MinCreationDate int
		MaxCreationDate int
	}{
		Band:            band,
		IsBandPage:      true,
		StaticPrefix:    h.staticPrefix,
		MapURL:          h.generateMapURL(band.Coordinates),
		MinCreationDate: 1950,
		MaxCreationDate: 2025,
	}

	h.render(w, "band", data)
}

func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if query == "" {
		h.json(w, []models.SearchResult{})
		return
	}
	results := h.service.Search(query)
	h.json(w, results)
}

func (h *Handlers) render(w http.ResponseWriter, pageKey string, data interface{}) {
	tmpl, ok := h.tmpl[pageKey]
	if !ok {
		log.Printf("Template key %s not found", pageKey)
		h.Error(w, http.StatusInternalServerError, "Template Error")
		return
	}

	var buf bytes.Buffer
	err := tmpl.ExecuteTemplate(&buf, "layout", data)
	if err != nil {
		log.Printf("Template execution error (%s): %v", pageKey, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

func (h *Handlers) Error(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	errData := struct {
		Code         int
		Message      string
		StaticPrefix string
		IsBandPage   bool
	}{
		Code:         code,
		Message:      msg,
		StaticPrefix: h.staticPrefix,
		IsBandPage:   true,
	}

	h.render(w, "error", errData)
}

func (h *Handlers) json(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON Encode error: %v", err)
	}
}

func (h *Handlers) parseFilters(r *http.Request) models.FilterState {
	q := r.URL.Query()

	cMin := strToInt(q.Get("creation_min"), 1960)
	cMax := strToInt(q.Get("creation_max"), 2018)

	var members []int
	for _, m := range q["members"] {
		if val, err := strconv.Atoi(m); err == nil {
			members = append(members, val)
		}
	}

	return models.FilterState{
		CreationDateMin: cMin,
		CreationDateMax: cMax,
		Min:             cMin,
		Max:             cMax,
		Members:         members,
		Locations:       q["locations"],
	}
}

func (h *Handlers) generateMapURL(coords map[string]models.Coordinate) string {
	if len(coords) == 0 {
		return ""
	}
	base := "https://static-maps.yandex.ru/1.x/?l=map&pt="
	var pts []string
	for _, c := range coords {
		pts = append(pts, fmt.Sprintf("%f,%f,pm2rdm", c.Lon, c.Lat))
	}
	return base + strings.Join(pts, "~")
}

func strToInt(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}
