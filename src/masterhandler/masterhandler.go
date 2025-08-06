package masterhandler

import (
	"fmt"
	"groupie-tracker/utils"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// --------------------------------------------------------------------------------------|

type MasterHandler = *_MasterHandler
type _MasterHandler struct {
	_htmls map[string]string
}

// --------------------------------------------------------------------------------------|

func CreateNewMasterHandler(htmlDir string) (MasterHandler, error) {
	if htmlDir[len(htmlDir)-1] != '/' {
		htmlDir += "/"
	}

	newMH := &_MasterHandler{
		_htmls: make(map[string]string),
	}

	templates, err := os.ReadDir(htmlDir)
	if err != nil {
		return nil, err
	}

	for _, template := range templates {
		if template.IsDir() {
			continue
		}
		data, err := os.ReadFile(htmlDir + template.Name())
		if err != nil {
			return nil, err
		}
		newMH._htmls[template.Name()] = string(data)
	}

	return newMH, nil
}

// --------------------------------------------------------------------------------------|

var count int = 0

func (h *_MasterHandler) createPreviewCard(img, name string) string {
	res := strings.ReplaceAll(h._htmls["previewcard.html"], "{{ .Image }}", img)
	res = strings.ReplaceAll(res, "{{ .BandName }}", name)

	if count < 2 {
		fmt.Printf("one PreviewCard\n%s", res)
		count++
	}

	return res
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) createCard(band utils.BandCard) string {
	res := strings.ReplaceAll(h._htmls["bandcard.html"], "{{ .Image }}", band.Image)
	res = strings.ReplaceAll(res, "{{ .BandName }}", band.Name)
	res = strings.ReplaceAll(res, "{{ .Members }}", strings.Join(band.Members, ", "))
	res = strings.ReplaceAll(res, "{{ .CreationDate }}", strconv.Itoa(band.CreationDate))
	res = strings.ReplaceAll(res, "{{ .FirstAlbum }}", band.FirstAlbum)
	// res = strings.ReplaceAll(res, "{{ .Locations }}", band.Locations)
	// res = strings.ReplaceAll(res, "{{ .ConcertDates }}", band.ConcertDates)
	// res = strings.ReplaceAll(res, "{{ .Relations }}", band.Relations)

	return res
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) Home(w http.ResponseWriter, r *http.Request) {
	var previewCards string
	var artists []utils.Band

	utils.GetAPI("https://groupietrackers.herokuapp.com/api/artists", &artists)

	for _, band := range artists {
		previewCards += h.createPreviewCard(band.Image, band.Name) + "\n"
	}
	fmt.Fprintln(os.Stderr, previewCards)

	res := strings.ReplaceAll(h._htmls["index.html"], "{{ .BandPreviewCards }}", previewCards)

	fmt.Fprintf(w, "%v", res)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) Card(w http.ResponseWriter, r *http.Request) {
	var artists []utils.BandCard
	var locations utils.Location
	var dates utils.Dates

	if r.URL.RawQuery == "" {
		h.error(w, http.StatusNotFound, "Unknown group")
		return
	}

	bandName := r.FormValue("bandName")

	if bandName == "" {
		h.error(w, http.StatusBadRequest, "Bad Request")
		return
	}

	utils.GetAPI("https://groupietrackers.herokuapp.com/api/artists", &artists)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/locations/1", &locations)
	utils.GetAPI("https://groupietrackers.herokuapp.com/api/dates/1", &dates)

	var bandCard string
	for _, band := range artists {
		if band.Name != bandName {
			continue
		}
		bandCard += h.createCard(band) + "\n"
	}

	fmt.Fprintf(w, "%v", bandCard)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) error(w http.ResponseWriter, errStatus int, desc string) {
	w.WriteHeader(errStatus)
	errStr := strconv.Itoa(errStatus)
	res := strings.ReplaceAll(h._htmls["error.html"], "{{ .Error }}", errStr)
	res = strings.ReplaceAll(res, "{{ .Description }}", desc)

	fmt.Fprintf(w, "%v", res)
}
