package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"groupie-tracker/internal/models"
)

type Geocoder interface {
	GetCoordinates(location string) (models.Coordinate, error)
	LoadCache() error
	SaveCache() error
}

type nominatimService struct {
	cachePath string
	cache     map[string]models.Coordinate
	mu        sync.RWMutex
	client    *http.Client
}

func NewGeocoder(cachePath string) Geocoder {
	return &nominatimService{
		cachePath: cachePath,
		cache:     make(map[string]models.Coordinate),
		client:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (s *nominatimService) GetCoordinates(location string) (models.Coordinate, error) {
	location = strings.ToLower(strings.TrimSpace(location))

	s.mu.RLock()
	coord, exists := s.cache[location]
	s.mu.RUnlock()
	if exists {
		return coord, nil
	}

	time.Sleep(1100 * time.Millisecond)

	query := s.prepareQuery(location)
	reqURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", url.QueryEscape(query))

	req, _ := http.NewRequest("GET", reqURL, nil)
	req.Header.Set("User-Agent", "GroupieTracker-Educational-Project")

	resp, err := s.client.Do(req)
	if err != nil {
		return models.Coordinate{}, err
	}
	defer resp.Body.Close()

	var results []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return models.Coordinate{}, err
	}

	if len(results) == 0 {
		return models.Coordinate{}, fmt.Errorf("no results for: %s", location)
	}

	newCoord := models.Coordinate{
		Lat: s.parseFloat(results[0].Lat),
		Lon: s.parseFloat(results[0].Lon),
	}

	s.mu.Lock()
	s.cache[location] = newCoord
	s.mu.Unlock()

	return newCoord, nil
}

func (s *nominatimService) LoadCache() error {
	file, err := os.ReadFile(s.cachePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	return json.Unmarshal(file, &s.cache)
}

func (s *nominatimService) SaveCache() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s.cache, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	return os.WriteFile(s.cachePath, data, 0644)
}

func (s *nominatimService) prepareQuery(location string) string {
	aliases := map[string]string{
		"usa": "USA",
		"uk":  "United Kingdom",
	}

	processed := strings.ReplaceAll(location, "_", " ")
	processed = strings.ReplaceAll(processed, "-", ", ")

	for k, v := range aliases {
		if strings.HasSuffix(processed, k) {
			processed = strings.TrimSuffix(processed, k) + v
		}
	}
	return processed
}

func (s *nominatimService) parseFloat(val string) float64 {
	var f float64
	fmt.Sscanf(val, "%f", &f)
	return f
}
