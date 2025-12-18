package service

import (
	"fmt"
	"html/template"
	"log"
	"sync"
	"time"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/models"
)

type Refresher struct {
	apiClient     api.DataFetcher
	geocoder      api.Geocoder
	updateTimeout time.Duration

	bands []models.Band
	mu    sync.RWMutex

	templates      *template.Template
	tmplPath       string
	tmplMu         sync.RWMutex
	lastTmplUpdate time.Time
}

func NewRefresher(fetcher api.DataFetcher, geo api.Geocoder, timeoutMs int64, tmplPath string) *Refresher {
	r := &Refresher{
		apiClient:     fetcher,
		geocoder:      geo,
		updateTimeout: time.Duration(timeoutMs) * time.Millisecond,
		tmplPath:      tmplPath,
	}

	if err := r.RefreshAll(); err != nil {
		log.Printf("Initial data fetch failed: %v", err)
	}

	return r
}

func (r *Refresher) StartBackgroundUpdate() {
	ticker := time.NewTicker(r.updateTimeout)
	go func() {
		for range ticker.C {
			log.Println("Starting scheduled data update...")
			if err := r.RefreshAll(); err != nil {
				log.Printf("Scheduled update failed: %v", err)
			}
		}
	}()
}

func (r *Refresher) RefreshAll() error {
	newBands, err := r.apiClient.FetchAllData()
	if err != nil {
		return err
	}

	r.mu.Lock()
	r.bands = newBands
	r.mu.Unlock()

	go r.enrichWithCoordinates()

	return nil
}

func (r *Refresher) GetBands() []models.Band {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.bands
}

func (r *Refresher) GetTemplates() (*template.Template, error) {
	r.tmplMu.Lock()
	defer r.tmplMu.Unlock()

	if r.templates == nil || time.Since(r.lastTmplUpdate) > 5*time.Second {
		tmpl, err := template.ParseGlob(r.tmplPath + "*.html")
		if err != nil {
			return nil, fmt.Errorf("failed to parse templates: %w", err)
		}
		r.templates = tmpl
		r.lastTmplUpdate = time.Now()
	}

	return r.templates, nil
}

func (r *Refresher) enrichWithCoordinates() {
	r.mu.Lock()
	bands := r.bands
	r.mu.Unlock()

	for i := range bands {
		for _, loc := range bands[i].Locations {
			if _, exists := bands[i].Coordinates[loc]; !exists {
				coord, err := r.geocoder.GetCoordinates(loc)
				if err != nil {
					log.Printf("Geocoding failed for %s: %v", loc, err)
					continue
				}

				r.mu.Lock()
				if bands[i].Coordinates == nil {
					bands[i].Coordinates = make(map[string]models.Coordinate)
				}
				bands[i].Coordinates[loc] = coord
				r.mu.Unlock()
			}
		}
	}
}
