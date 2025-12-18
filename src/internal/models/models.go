package models

import "sync"

type Band struct {
	ID             int                   `json:"id"`
	Image          string                `json:"image"`
	Name           string                `json:"name"`
	Members        []string              `json:"members"`
	CreationDate   int                   `json:"creationDate"`
	FirstAlbum     string                `json:"firstAlbum"`
	Locations      []string              `json:"locations"`
	ConcertDates   []string              `json:"concertDates"`
	DatesLocations map[string][]string   `json:"datesLocations"`
	Coordinates    map[string]Coordinate `json:"coordinates"`
	mu             sync.RWMutex
}

// AddCoordinate provides thread-safe access to the coordinates map.
func (b *Band) AddCoordinate(loc string, coord Coordinate) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Coordinates == nil {
		b.Coordinates = make(map[string]Coordinate)
	}
	b.Coordinates[loc] = coord
}

type Coordinate struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type FilterState struct {
	CreationDateMin int
	CreationDateMax int
	Min             int
	Max             int
	Members         []int
	Locations       []string
}

// internal/models/models.go
type SearchResult struct {
	Value string `json:"value"` 
	Type  string `json:"type"`
	ID    int    `json:"id"`
}

type PageData struct {
	Bands           []*Band
	Filters         FilterState
	StaticPrefix    string
	IsBandPage      bool
	DataStatus      string
	MinCreationDate int
	MaxCreationDate int
	MemberOptions   []int
}
