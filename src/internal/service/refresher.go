package service

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/filters"
	"groupie-tracker/internal/models"
)

//--------------------------------------------------------------------------------------|

type Refresher struct {
	fetcher  api.DataFetcher
	geocoder api.Geocoder
	bands    atomic.Value
	index    atomic.Value
	bounds   atomic.Value
	ready    atomic.Value
}

//--------------------------------------------------------------------------------------|

func NewRefresher(f api.DataFetcher, g api.Geocoder) *Refresher {
	r := &Refresher{fetcher: f, geocoder: g}
	r.bands.Store([]*models.Band{})
	r.index.Store(make(models.SearchIndex))
	r.bounds.Store(models.PageData{})
	r.ready.Store(false)
	return r
}

//--------------------------------------------------------------------------------------|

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
	r.index.Store(r.buildIndex(newBands))
	r.bounds.Store(r.ComputeBounds(newBands))
	r.ready.Store(true)

	log.Println("Internal structures updated.")

	return nil
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) buildIndex(bands []*models.Band) models.SearchIndex {
	idx := make(models.SearchIndex)
	for _, b := range bands {
		r.addToIndex(idx, b.Name, "artist", b.Name, b.ID)

		for _, m := range b.Members {
			r.addToIndex(idx, m, "member", b.Name, b.ID)
		}

		for _, loc := range b.Locations {
			r.addToIndex(idx, filters.FormatLocation(loc), "location", b.Name, b.ID)
		}

		r.addToIndex(idx, strconv.Itoa(b.CreationDate), "creation date", b.Name, b.ID)
		r.addToIndex(idx, b.FirstAlbum, "first album", b.Name, b.ID)
	}
	return idx
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) addToIndex(idx models.SearchIndex, val, typ, name string, id int) {
	key := strings.ToLower(val)
	res := models.SearchResult{
		Value:    val,
		Type:     typ,
		ID:       id,
		BandName: name,
	}
	idx[key] = append(idx[key], res)
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) GetBands() []*models.Band {
	return r.bands.Load().([]*models.Band)
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) GetCachedBounds() models.PageData {
	val := r.bounds.Load()
	if val == nil {
		return models.PageData{}
	}
	return val.(models.PageData)
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) GetBandByName(name string) (*models.Band, error) {
	bands := r.GetBands()
	for _, b := range bands {
		if strings.EqualFold(b.Name, name) {
			return b, nil
		}
	}
	return nil, fmt.Errorf("band not found")
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) GetBandByID(id int) (*models.Band, error) {
	bands := r.GetBands()
	for _, b := range bands {
		if b.ID == id {
			return b, nil
		}
	}
	return &models.Band{}, fmt.Errorf("band ID %d not found", id)
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) Search(query string) []models.SearchResult {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return []models.SearchResult{}
	}

	val := r.index.Load()
	if val == nil {
		return []models.SearchResult{}
	}
	idx := val.(models.SearchIndex)

	var results []models.SearchResult
	seen := make(map[string]bool)

	for key, matches := range idx {
		if strings.Contains(key, query) {
			for _, m := range matches {
				uid := fmt.Sprintf("%d-%s-%s", m.ID, m.Type, m.Value)
				if !seen[uid] {
					results = append(results, m)
					seen[uid] = true
				}
			}
		}
	}
	return results
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) IsReady() bool {
	return r.ready.Load().(bool)
}
