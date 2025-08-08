package utils

type SrvConfig struct {
	StaticPath      string `json:"staticPath"`
	TemplatePath    string `json:"templatePath"`
	IP              string `json:"ip"`
	Port            uint16 `json:"port"`
	BrowserSrc      string `json:"browserSrc"`
	PatternHome     string `json:"patternHome"`
	PatternBandInfo string `json:"patternBandInfo"`
}

type BandID = int

type Base = map[BandID]Band

type Band struct {
	ID             BandID              `json:"id"`
	Image          string              `json:"image"`
	Name           string              `json:"name"`
	Members        []string            `json:"members"`
	CreationDate   int                 `json:"creationDate"`
	FirstAlbum     string              `json:"firstAlbum"`
	Locations      []string            `json:"locations"`    // TODO nahui
	ConcertDates   []string            `json:"concertDates"` // TODO nahui
	DatesLocations map[string][]string `json:"datesLocations"`
}

// --------------------------------------------------------------------------------------|

type Artist struct {
	ID           BandID   `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

// --------------------------------------------------------------------------------------|

// TODO nahui
type Location struct {
	ID        BandID   `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

// TODO nahui
type Dates struct {
	ID    BandID   `json:"id"`
	Dates []string `json:"dates"`
}

type Relation struct {
	ID             BandID              `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// --------------------------------------------------------------------------------------|

type Data struct {
	Index []Band `json:"index"`
}

type LocationsData struct {
	Index []Location `json:"index"`
}

type DatesData struct {
	Index []Dates `json:"index"`
}

type RelationsData struct {
	Index []Relation `json:"index"`
}
