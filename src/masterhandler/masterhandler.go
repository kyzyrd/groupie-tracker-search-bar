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

func (h *_MasterHandler) createPreviewCard(img, name string) string {
	res := strings.ReplaceAll(h._htmls["card.html"], "{{ .Image }}", img)
	res = strings.ReplaceAll(res, "{{ .BandName }}", name)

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
	// fmt.Println(previewCards)

	res := strings.ReplaceAll(h._htmls["index.html"], "{{ .BandPreviewCards }}", previewCards)

	fmt.Fprintf(w, "%v", res)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) error(w http.ResponseWriter, errStatus int, desc string) {
	w.WriteHeader(errStatus)
	errStr := strconv.Itoa(errStatus)
	res := strings.ReplaceAll(h._htmls["error.html"], "{{ .Error }}", errStr)
	res = strings.ReplaceAll(res, "{{ .Description }}", desc)

	fmt.Fprintf(w, "%v", res)
}
