package service

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/models"
)

type Refresher struct {
	fetcher  api.DataFetcher
	geocoder api.Geocoder
	bands    atomic.Value
	ready    atomic.Bool
}

func NewRefresher(f api.DataFetcher, g api.Geocoder) *Refresher {
	r := &Refresher{fetcher: f, geocoder: g}
	r.bands.Store([]*models.Band{})
	r.ready.Store(false)
	return r
}

func (r *Refresher) RefreshAll() error {
	newBands, err := r.fetcher.FetchAllData()
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, 5)

	for i := range newBands {
		wg.Add(1)
		go func(b *models.Band) {
			defer wg.Done()
			for _, loc := range b.Locations {
				sem <- struct{}{}
				coord, err := r.geocoder.GetCoordinates(loc)
				<-sem
				if err == nil {
					b.AddCoordinate(loc, coord)
				}
			}
		}(newBands[i])
	}

	wg.Wait()
	r.bands.Store(newBands)
	r.ready.Store(true)
	return nil
}

func (r *Refresher) GetBands() []*models.Band {
	return r.bands.Load().([]*models.Band)
}

func (r *Refresher) GetBandByName(name string) (*models.Band, error) {
	bands := r.GetBands()
	for _, b := range bands {
		if strings.EqualFold(b.Name, name) {
			return b, nil
		}
	}
	return nil, fmt.Errorf("band not found")
}

func (r *Refresher) GetBandByID(id int) (*models.Band, error) {
	bands := r.GetBands()
	for _, b := range bands {
		if b.ID == id {
			return b, nil
		}
	}
	return &models.Band{}, fmt.Errorf("band ID %d not found", id)
}

func (r *Refresher) Search(query string) []models.SearchResult {
	var results []models.SearchResult
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return results
	}

	bands := r.GetBands()
	for _, b := range bands {
		if strings.Contains(strings.ToLower(b.Name), query) {
			results = append(results, models.SearchResult{Value: b.Name, Type: "artist", ID: b.ID})
		}

		for _, m := range b.Members {
			if strings.Contains(strings.ToLower(m), query) {
				results = append(results, models.SearchResult{Value: m, Type: "member", ID: b.ID})
			}
		}

		if strings.Contains(strconv.Itoa(b.CreationDate), query) {
			results = append(results, models.SearchResult{Value: strconv.Itoa(b.CreationDate), Type: "creation date", ID: b.ID})
		}

		if strings.Contains(b.FirstAlbum, query) {
			results = append(results, models.SearchResult{Value: b.FirstAlbum, Type: "first album", ID: b.ID})
		}

		for _, loc := range b.Locations {
			if strings.Contains(strings.ToLower(loc), query) {
				formattedLoc := FormatLocation(loc)
				displayValue := fmt.Sprintf("%s (%s)", b.Name, formattedLoc)
				results = append(results, models.SearchResult{Value: displayValue, Type: "location", ID: b.ID})
			}
		}
	}
	return results
}

func (r *Refresher) IsReady() bool {
	return r.ready.Load()
}
