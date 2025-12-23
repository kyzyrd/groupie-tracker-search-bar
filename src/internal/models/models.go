package models

import "sync"

//--------------------------------------------------------------------------------------|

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

//--------------------------------------------------------------------------------------|

func (b *Band) AddCoordinate(loc string, coord Coordinate) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Coordinates == nil {
		b.Coordinates = make(map[string]Coordinate)
	}
	b.Coordinates[loc] = coord
}

//--------------------------------------------------------------------------------------|

type Coordinate struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

//--------------------------------------------------------------------------------------|

type SearchResult struct {
	Value    string `json:"value"`
	Type     string `json:"type"`
	ID       int    `json:"id"`
	BandName string `json:"bandName"`
}

type SearchIndex map[string][]SearchResult

//--------------------------------------------------------------------------------------|

type FilterState struct {
	CreationDateMin int
	CreationDateMax int
	AlbumDateMin    int
	AlbumDateMax    int
	Members         []int
	Locations       []string
}

//--------------------------------------------------------------------------------------|

type PageData struct {
	Bands           []*Band
	Filters         FilterState
	LocationOptions []string
	MemberOptions   []int
	MinCreationDate int
	MaxCreationDate int
	MinAlbumDate    int
	MaxAlbumDate    int
	IsBandPage      bool
	StaticPrefix    string
}
