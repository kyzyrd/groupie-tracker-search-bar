package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"groupie-tracker/internal/models"
)

//--------------------------------------------------------------------------------------|

type DataFetcher interface {
	FetchAllData() ([]*models.Band, error)
}

type APIConfig struct {
	Artists   string
	Locations string
	Dates     string
	Relation  string
}

type groupieClient struct {
	urls       APIConfig
	httpClient *http.Client
}

//--------------------------------------------------------------------------------------|

func NewClient(urls APIConfig) DataFetcher {
	return &groupieClient{
		urls: urls,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

//--------------------------------------------------------------------------------------|

func (c *groupieClient) FetchAllData() ([]*models.Band, error) {
	var wg sync.WaitGroup
	errChan := make(chan error, 4)

	var artists []artistReq
	var locations struct {
		Index []locationReq `json:"index"`
	}
	var dates struct {
		Index []dateReq `json:"index"`
	}
	var relations struct {
		Index []relationReq `json:"index"`
	}

	wg.Add(4)
	go func() { defer wg.Done(); errChan <- c.getJSON(c.urls.Artists, &artists) }()
	go func() { defer wg.Done(); errChan <- c.getJSON(c.urls.Locations, &locations) }()
	go func() { defer wg.Done(); errChan <- c.getJSON(c.urls.Dates, &dates) }()
	go func() { defer wg.Done(); errChan <- c.getJSON(c.urls.Relation, &relations) }()

	wg.Wait()
	close(errChan)

	for err := range errChan {
		if err != nil {
			return nil, fmt.Errorf("api fetch error: %w", err)
		}
	}

	return c.merge(artists, locations.Index, dates.Index, relations.Index), nil
}

//--------------------------------------------------------------------------------------|

func (c *groupieClient) getJSON(url string, target interface{}) error {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

//--------------------------------------------------------------------------------------|

func (c *groupieClient) merge(
	rawArtists []artistReq,
	rawLocs []locationReq,
	rawDates []dateReq,
	rawRels []relationReq,
) []*models.Band {

	locMap := make(map[int]locationReq)
	for _, l := range rawLocs {
		locMap[l.ID] = l
	}

	dateMap := make(map[int]dateReq)
	for _, d := range rawDates {
		dateMap[d.ID] = d
	}

	relMap := make(map[int]relationReq)
	for _, r := range rawRels {
		relMap[r.ID] = r
	}

	bands := make([]*models.Band, 0, len(rawArtists))

	for _, a := range rawArtists {
		band := &models.Band{
			ID:           a.ID,
			Image:        a.Image,
			Name:         a.Name,
			Members:      a.Members,
			CreationDate: a.CreationDate,
			FirstAlbum:   a.FirstAlbum,
			Coordinates:  make(map[string]models.Coordinate),
		}

		if l, ok := locMap[a.ID]; ok {
			band.Locations = l.Locations
		}
		if d, ok := dateMap[a.ID]; ok {
			band.ConcertDates = d.Dates
		}
		if r, ok := relMap[a.ID]; ok {
			band.DatesLocations = r.DatesLocations
		}

		bands = append(bands, band)
	}

	return bands
}

//--------------------------------------------------------------------------------------|

type artistReq struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

type locationReq struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
}

type dateReq struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type relationReq struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}
