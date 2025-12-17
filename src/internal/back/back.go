package back

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"groupie-tracker/internal/refresher"
	"groupie-tracker/internal/utils"
)

//--------------------------------------------------------------------------------------|

type _Back struct {
	_templates   *template.Template
	_base        utils.Base
	_refresher   *refresher.Refresher
	_mTemplate   sync.RWMutex
	_mBase       sync.RWMutex
	_rapidApiKey string
}

//--------------------------------------------------------------------------------------|

func CreateNewBack(tmplPath string, updTimeout int64, rapidApiKey string) (*_Back, error) {
	if !strings.HasSuffix(tmplPath, "/") {
		tmplPath += "/"
	}

	newMH := &_Back{
		_templates:   nil,
		_mTemplate:   sync.RWMutex{},
		_mBase:       sync.RWMutex{},
		_rapidApiKey: rapidApiKey,
	}

	newMH._refresher = refresher.CreateNewRefresher(refresher.RefresherArgs{
		Templates:     &newMH._templates,
		Base:          &newMH._base,
		TemplatePath:  tmplPath,
		ArtistsAPI:    "https://groupietrackers.herokuapp.com/api/artists",
		LocationsAPI:  "https://groupietrackers.herokuapp.com/api/locations",
		DatesAPI:      "https://groupietrackers.herokuapp.com/api/dates",
		RelationAPI:   "https://groupietrackers.herokuapp.com/api/relation",
		RapidApiKey:   rapidApiKey,
		MTemplate:     &newMH._mTemplate,
		MBase:         &newMH._mBase,
		UpdateTimeout: updTimeout,
	})

	return newMH, nil
}

//--------------------------------------------------------------------------------------|

func (h *_Back) executeTemplate(w io.Writer, templateName string, data interface{}) error {
	if err := h._refresher.UpdateTemplates(); err != nil {
		return fmt.Errorf("template update failed: %w", err)
	}

	h._mTemplate.Lock()
	defer h._mTemplate.Unlock()

	if h._templates == nil {
		return fmt.Errorf("templates not loaded")
	}

	return h._templates.ExecuteTemplate(w, templateName, data)
}

//--------------------------------------------------------------------------------------|

func (h *_Back) getBand(bandName string) (utils.Band, error) {
	h._mBase.RLock()
	defer h._mBase.RUnlock()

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

//--------------------------------------------------------------------------------------|

func (h *_Back) error(w http.ResponseWriter, errStatus int, desc string) {
	errStr := strconv.Itoa(errStatus)

	data := struct {
		Error       string
		Description string
	}{
		Error:       errStr,
		Description: desc,
	}

	var buf strings.Builder
	if err := h.executeTemplate(&buf, "error.html", data); err != nil {
		http.Error(w, desc, errStatus)
		return
	}

	w.WriteHeader(errStatus)
	fmt.Fprint(w, buf.String())
}
