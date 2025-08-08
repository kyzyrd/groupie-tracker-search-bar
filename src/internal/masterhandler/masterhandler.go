package masterhandler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"groupie-tracker/internal/refresher"
	"groupie-tracker/internal/utils"
)

// --------------------------------------------------------------------------------------|

type (
	MasterHandler  = *_MasterHandler
	_MasterHandler struct {
		_templates         map[string]string
		_base              utils.Base
		_refresher         refresher.Refresher
		_mTemplate, _mBase *refresher.Mutex
		_artists           []utils.Artist
		_locations         map[int][]string
		_dates             map[int][]string
		_relations         map[int]map[string][]string
	}
)

// --------------------------------------------------------------------------------------|

func CreateNewMasterHandler(templatePath string) (MasterHandler, error) {
	if !strings.HasSuffix(templatePath, "/") {
		templatePath += "/"
	}

	newMH := &_MasterHandler{
		_templates: make(map[string]string),
		_locations: make(map[int][]string),
		_dates:     make(map[int][]string),
		_relations: make(map[int]map[string][]string),
		_mTemplate: &refresher.Mutex{},
		_mBase:     &refresher.Mutex{},
	}

	newMH._refresher = refresher.CreateNewRefresher(refresher.RefresherArgs{
		Templates:    &newMH._templates,
		Base:         &newMH._base,
		TemplatePath: templatePath,
		ArtistsAPI:   "https://groupietrackers.herokuapp.com/api/artists",
		RelationAPI:  "https://groupietrackers.herokuapp.com/api/relation",
		MTemplate:    newMH._mTemplate,
		MBase:        newMH._mBase,
	})

	return newMH, nil
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) error(w http.ResponseWriter, errStatus int, desc string) {
	w.WriteHeader(errStatus)
	errStr := strconv.Itoa(errStatus)
	h._mTemplate.Lock()
	html := h._templates["error.html"]
	h._mTemplate.Unlock()

	html = strings.ReplaceAll(html, "{{ .Error }}", errStr)
	html = strings.ReplaceAll(html, "{{ .Description }}", desc)

	fmt.Fprintf(w, "%v", html)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) RefreshData() error {
	var artists []utils.Artist
	var locations utils.LocationsData
	var dates utils.DatesData
	var relations utils.RelationsData

	utils.GetAPI("https://groupietrackers.herokuapp.com/api/artists", &artists)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/locations", &locations)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/dates", &dates)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/relation", &relations)

	h._artists = artists

	h._locations = make(map[int][]string)
	for _, l := range locations.Index {
		h._locations[l.ID] = l.Locations
	}

	h._dates = make(map[int][]string)
	for _, d := range dates.Index {
		h._dates[d.ID] = d.Dates
	}

	h._relations = make(map[int]map[string][]string)
	for _, r := range relations.Index {
		h._relations[r.ID] = r.DatesLocations
	}

	return nil
}
