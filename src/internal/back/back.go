package back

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
	Back  = *_Back
	_Back struct {
		_templates         map[string]string
		_base              utils.Base
		_refresher         *refresher.Refresher
		_mTemplate, _mBase *refresher.Mutex
	}
)

// --------------------------------------------------------------------------------------|

func CreateNewBack(tmplPath string, updTimeout int64) (Back, error) {
	if !strings.HasSuffix(tmplPath, "/") {
		tmplPath += "/"
	}

	newMH := &_Back{
		_templates: make(map[string]string),
		_mTemplate: &refresher.Mutex{},
		_mBase:     &refresher.Mutex{},
	}

	newMH._refresher = refresher.CreateNewRefresher(refresher.RefresherArgs{
		Templates:     &newMH._templates,
		Base:          &newMH._base,
		TemplatePath:  tmplPath,
		ArtistsAPI:    "https://groupietrackers.herokuapp.com/api/artists",
		LocationsAPI:  "https://groupietrackers.herokuapp.com/api/locations",
		DatesAPI:      "https://groupietrackers.herokuapp.com/api/dates",
		RelationAPI:   "https://groupietrackers.herokuapp.com/api/relation",
		MTemplate:     newMH._mTemplate,
		MBase:         newMH._mBase,
		UpdateTimeout: updTimeout,
	})

	return newMH, nil
}

// --------------------------------------------------------------------------------------|

func (h *_Back) getTemplate(templateName string) (string, error) {
	if err := h._refresher.UpdateTemplates(); err != nil {
		return "", fmt.Errorf("template update failed: %w", err)
	}

	h._mTemplate.Lock()
	defer h._mTemplate.Unlock()

	html, ok := h._templates[templateName]
	if !ok {
		return "", fmt.Errorf("template %q not found", templateName)
	}
	return html, nil
}

// --------------------------------------------------------------------------------------|

func (h *_Back) getBand(bandName string) (utils.Band, error) {
	if err := h._refresher.UpdateBase(); err != nil {
		return utils.Band{}, fmt.Errorf("base update failed: %w", err)
	}

	h._mBase.Lock()
	defer h._mBase.Unlock()

	band, found := h._base[bandName]
	if !found {
		return utils.Band{}, fmt.Errorf("band %q not found", bandName)
	}
	return band, nil
}

// --------------------------------------------------------------------------------------|

func (h *_Back) error(w http.ResponseWriter, errStatus int, desc string) {
	w.WriteHeader(errStatus)
	errStr := strconv.Itoa(errStatus)

	html, err := h.getTemplate("error.html")
	if err != nil {
		http.Error(w, desc, errStatus)
		return
	}

	html = strings.ReplaceAll(html, "{{ .Error }}", errStr)
	html = strings.ReplaceAll(html, "{{ .Description }}", desc)

	fmt.Fprint(w, html)
}
