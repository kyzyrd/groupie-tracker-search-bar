package utils

type SrvConfig struct {
	StaticPath      string `json:"staticPath"`
	TemplatePath    string `json:"templatePath"`
	IP              string `json:"ip"`
	Port            uint16 `json:"port"`
	BrowserSrc      string `json:"browserSrc"`
	PatternHome     string `json:"patternHome"`
	PatternBandInfo string `json:"patternBandInfo"`
	UpdateTimeout   int64  `json:"updateTimeout"`
}

type Base = map[string]Band

type Band struct {
	ID             int                 `json:"id"`
	Image          string              `json:"image"`
	Name           string              `json:"name"`
	Members        []string            `json:"members"`
	CreationDate   int                 `json:"creationDate"`
	FirstAlbum     string              `json:"firstAlbum"`
	Locations      []string            `json:"locations"`    // TODO для реализации опциональной фильтрации
	ConcertDates   []string            `json:"concertDates"` // TODO для реализации опциональной фильтрации
	DatesLocations map[string][]string `json:"datesLocations"`
}

// --------------------------------------------------------------------------------------|

type Artist struct {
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

// --------------------------------------------------------------------------------------|

// TODO для реализации опциональной фильтрации
type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

// TODO для реализации опциональной фильтрации
type Dates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type Relation struct {
	ID             int                 `json:"id"`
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
