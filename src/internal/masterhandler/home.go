package masterhandler

import (
	"fmt"
	"net/http"
	"strings"
)

// ---------------------------------------------------------------------------------------|

func (h *_MasterHandler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.error(w, http.StatusNotFound, "Page not found")
		return
	}

	if err := h._refresher.UpdateBase(); err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to update band list")
		return
	}

	var previewCards string
	h._mBase.Lock()
	for _, band := range h._base {
		card, err := h.createPreviewCard(band.Image, band.Name)
		if err != nil {
			h._mBase.Unlock()
			h.error(w, http.StatusInternalServerError, "Failed to render preview card")
			return
		}
		previewCards += card
	}
	h._mBase.Unlock()

	html, err := h.getTemplate("index.html")
	if err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to load template")
		return
	}

	html = strings.ReplaceAll(html, "{{ .PreviewCards }}", previewCards)
	fmt.Fprint(w, html)
}

// ---------------------------------------------------------------------------------------|

func (h *_MasterHandler) createPreviewCard(img, name string) (string, error) {
	html, err := h.getTemplate("previewcard.html")
	if err != nil {
		return "", err
	}
	html = strings.ReplaceAll(html, "{{ .Image }}", img)
	html = strings.ReplaceAll(html, "{{ .BandName }}", name)
	return html, nil
}
