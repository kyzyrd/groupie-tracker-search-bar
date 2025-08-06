package utils

// ---------------------------------------------------------------------------------------|

type Base = map[int]BandCard

// ---------------------------------------------------------------------------------------|

type BandCard struct {
	ID           int        `json:"id"`
	Image        string     `json:"image"`
	Name         string     `json:"name"`
	Members      []string   `json:"members"`
	CreationDate int        `json:"creationDate"`
	FirstAlbum   string     `json:"firstAlbum"`
	Locations    []Location `json:"locations"`
	ConcertDates []Dates    `json:"concertDates"`
	Relations    []Relation `json:"relations"`
}

// ---------------------------------------------------------------------------------------|

type Band struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

type Dates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type Relation struct {
	ID            int               `json:"id"`
	DatesLocation map[string]string `json:"datesLocations"`
}
