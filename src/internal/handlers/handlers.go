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

	"groupie-tracker/internal/filters"
	"groupie-tracker/internal/models"
	"groupie-tracker/internal/service"
)

//--------------------------------------------------------------------------------------|

type Handlers struct {
	service      *service.Refresher
	tmpl         map[string]*template.Template
	staticPrefix string
}

//--------------------------------------------------------------------------------------|

func New(s *service.Refresher, tmplPath, staticPrefix string) (*Handlers, error) {
	layout := filepath.Join(tmplPath, "layout.html")

	funcMap := template.FuncMap{
		"formatLoc": filters.FormatLocation,
		"join":      strings.Join,
	}

	configs := map[string][]string{
		"home":  {layout, filepath.Join(tmplPath, "index.html"), filepath.Join(tmplPath, "previewcard.html")},
		"band":  {layout, filepath.Join(tmplPath, "bandcard.html")},
		"error": {layout, filepath.Join(tmplPath, "error.html")},
	}

	parsed := make(map[string]*template.Template)
	for name, files := range configs {
		t, err := template.New(filepath.Base(files[0])).Funcs(funcMap).ParseFiles(files...)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s templates: %w", name, err)
		}
		parsed[name] = t
	}

	return &Handlers{
		service:      s,
		tmpl:         parsed,
		staticPrefix: staticPrefix,
	}, nil
}

//--------------------------------------------------------------------------------------|

func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
	pageData := h.service.GetCachedBounds()

	filterState := h.parseFilters(r,
		pageData.MinCreationDate, pageData.MaxCreationDate,
		pageData.MinAlbumDate, pageData.MaxAlbumDate,
	)

	allBands := h.service.GetBands()
	filteredBands := filters.ApplyFilters(allBands, filterState)

	data := models.PageData{
		Bands:           filteredBands,
		Filters:         filterState,
		LocationOptions: pageData.LocationOptions,
		MemberOptions:   pageData.MemberOptions,
		MinCreationDate: pageData.MinCreationDate,
		MaxCreationDate: pageData.MaxCreationDate,
		MinAlbumDate:    pageData.MinAlbumDate,
		MaxAlbumDate:    pageData.MaxAlbumDate,
		IsBandPage:      false,
		StaticPrefix:    h.staticPrefix,
	}

	h.render(w, "home", data)
}

//--------------------------------------------------------------------------------------|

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
		IsBandPage   bool
		StaticPrefix string
		MapURL       string
	}{
		Band:         band,
		IsBandPage:   true,
		StaticPrefix: h.staticPrefix,
		MapURL:       h.generateMapURL(band.Coordinates),
	}

	h.render(w, "band", data)
}

//--------------------------------------------------------------------------------------|

func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if !h.service.IsReady() || query == "" {
		h.json(w, []models.SearchResult{})
		return
	}
	results := h.service.Search(query)
	h.json(w, results)
}

//--------------------------------------------------------------------------------------|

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

//--------------------------------------------------------------------------------------|

func (h *Handlers) Error(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	errData := struct {
		Code         int
		Message      string
		IsBandPage   bool
		StaticPrefix string
	}{
		Code:         code,
		Message:      msg,
		IsBandPage:   true,
		StaticPrefix: h.staticPrefix,
	}

	h.render(w, "error", errData)
}

//--------------------------------------------------------------------------------------|

func (h *Handlers) json(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON Encode error: %v", err)
	}
}

//--------------------------------------------------------------------------------------|

func (h *Handlers) parseFilters(r *http.Request, dMinC, dMaxC, dMinA, dMaxA int) models.FilterState {
	q := r.URL.Query()

	return models.FilterState{
		CreationDateMin: strToInt(q.Get("creation_min"), dMinC),
		CreationDateMax: strToInt(q.Get("creation_max"), dMaxC),
		AlbumDateMin:    strToInt(q.Get("album_min"), dMinA),
		AlbumDateMax:    strToInt(q.Get("album_max"), dMaxA),
		Members:         h.parseMemberFilters(q["members"]),
		Locations:       q["locations"],
	}
}

//--------------------------------------------------------------------------------------|

func (h *Handlers) parseMemberFilters(memberStrings []string) []int {
	var members []int
	for _, m := range memberStrings {
		if val, err := strconv.Atoi(m); err == nil {
			members = append(members, val)
		}
	}
	return members
}

//--------------------------------------------------------------------------------------|

func (h *Handlers) generateMapURL(coords map[string]models.Coordinate) string {
	if len(coords) == 0 {
		return ""
	}
	base := "https://static-maps.yandex.ru/1.x/?l=map&pt="
	var pts []string
	for _, c := range coords {
		pts = append(pts, fmt.Sprintf("%f,%f,pm2drm", c.Lon, c.Lat))
	}
	return base + strings.Join(pts, "~")
}

//--------------------------------------------------------------------------------------|

func strToInt(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}
