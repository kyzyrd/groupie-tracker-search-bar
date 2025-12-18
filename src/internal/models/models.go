package models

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
}

type Coordinate struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type FilterState struct {
	CreationDateMin int
	CreationDateMax int
	FirstAlbumMin   int
	FirstAlbumMax   int
	Members         []int
	Locations       []string
}

type PageData struct {
	Bands           []Band
	Locations       []string
	MinCreationDate int
	MaxCreationDate int
	MinAlbumDate    int
	MaxAlbumDate    int
	Filters         FilterState
	BrowserSrc      string
}
