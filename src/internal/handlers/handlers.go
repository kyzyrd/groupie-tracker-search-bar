package handlers

import (
	"groupie-tracker/internal/service"
	"net/http"
)

type Handlers struct {
	service    *service.Refresher
	tmplPath   string
	browserSrc string
}

func New(s *service.Refresher, tmplPath, browserSrc string) *Handlers {
	return &Handlers{
		service:    s,
		tmplPath:   tmplPath,
		browserSrc: browserSrc,
	}
}

func (h *Handlers) error(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	tmpl, err := h.service.GetTemplates()
	if err != nil {
		http.Error(w, msg, status)
		return
	}
	tmpl.ExecuteTemplate(w, "error.html", map[string]interface{}{
		"Status":  status,
		"Message": msg,
	})
}
