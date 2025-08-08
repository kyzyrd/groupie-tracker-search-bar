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

func CreateNewMasterHandler(tmplPath string, updTimeout int64) (MasterHandler, error) {
	if !strings.HasSuffix(tmplPath, "/") {
		tmplPath += "/"
	}

	newMH := &_MasterHandler{
		_templates: make(map[string]string),
		_mTemplate: &refresher.Mutex{},
		_mBase:     &refresher.Mutex{},
	}

	newMH._refresher = refresher.CreateNewRefresher(refresher.RefresherArgs{
		Templates:     &newMH._templates,
		Base:          &newMH._base,
		TemplatePath:  tmplPath,
		ArtistsAPI:    "https://groupietrackers.herokuapp.com/api/artists",
		RelationAPI:   "https://groupietrackers.herokuapp.com/api/relation",
		MTemplate:     newMH._mTemplate,
		MBase:         newMH._mBase,
		UpdateTimeout: updTimeout,
	})

	return newMH, nil
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) getTemplate(templateName string) (string, error) {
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

func (h *_MasterHandler) getBand(bandName string) (utils.Band, error) {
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

func (h *_MasterHandler) error(w http.ResponseWriter, errStatus int, desc string) {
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
