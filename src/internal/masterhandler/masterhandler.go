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
		_refresher         *refresher.Refresher
		_mTemplate, _mBase *refresher.Mutex
	}
)

// --------------------------------------------------------------------------------------|

func CreateNewMasterHandler(templatePath string, updateTimeout int64) (MasterHandler, error) {
	if !strings.HasSuffix(templatePath, "/") {
		templatePath += "/"
	}

	newMH := &_MasterHandler{
		_templates: make(map[string]string),
		_mTemplate: &refresher.Mutex{},
		_mBase:     &refresher.Mutex{},
	}

	newMH._refresher = refresher.CreateNewRefresher(refresher.RefresherArgs{
		Templates:     &newMH._templates,
		Base:          &newMH._base,
		TemplatePath:  templatePath,
		ArtistsAPI:    "https://groupietrackers.herokuapp.com/api/artists",
		RelationAPI:   "https://groupietrackers.herokuapp.com/api/relation",
		MTemplate:     newMH._mTemplate,
		MBase:         newMH._mBase,
		UpdateTimeout: updateTimeout,
	})

	return newMH, nil
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) getTemplate(templateName string) (html string, ok bool) {
	if err := h._refresher.UpdateTemplates(); err != nil {
		return "", false
	}

	h._mTemplate.Lock()
	html, ok = h._templates[templateName]
	h._mTemplate.Unlock()

	return
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) getBand(bandName string) (band utils.Band, found bool) {
	if err := h._refresher.UpdateBase(); err != nil {
		return utils.Band{}, false
	}

	h._mBase.Lock()
	band, found = h._base[bandName]
	h._mBase.Unlock()

	return
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) error(w http.ResponseWriter, errStatus int, desc string) {
	w.WriteHeader(errStatus)
	errStr := strconv.Itoa(errStatus)

	html, _ := h.getTemplate("error.html")
	html = strings.ReplaceAll(html, "{{ .Error }}", errStr)
	html = strings.ReplaceAll(html, "{{ .Description }}", desc)

	fmt.Fprintf(w, "%v", html)
}
