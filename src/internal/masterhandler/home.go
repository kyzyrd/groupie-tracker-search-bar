package masterhandler

import (
	"fmt"
	"net/http"
	"strings"
)

func (h *_MasterHandler) Home(w http.ResponseWriter, r *http.Request) {
	var previewCards string

	h._mBase.Lock()
	for _, band := range h._base {
		previewCards += h.createPreviewCard(band.Image, band.Name)
	}
	h._mBase.Unlock()

	html, _ := h.getTemplate("index.html")
	html = strings.ReplaceAll(html, "{{ .BandPreviewCards }}", previewCards)
	fmt.Fprintf(w, "%v", html)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) createPreviewCard(img, name string) string {
	html, _ := h.getTemplate("previewcard.html")
	html = strings.ReplaceAll(html, "{{ .Image }}", img)
	html = strings.ReplaceAll(html, "{{ .BandName }}", name)
	return html
}
