package masterhandler

import (
	"fmt"
	"net/http"
	"strings"
)

func (h *_MasterHandler) Home(w http.ResponseWriter, r *http.Request) {
	var previewCards string

	for _, band := range h._artists {
		previewCards += h.createPreviewCard(band.Image, band.Name)
	}
	html := strings.ReplaceAll(h._templates["index.html"], "{{ .BandPreviewCards }}", previewCards)
	fmt.Fprintf(w, "%v", html)
}

// --------------------------------------------------------------------------------------|

func (h *_MasterHandler) createPreviewCard(img, name string) string {
	html := strings.ReplaceAll(h._templates["previewcard.html"], "{{ .Image }}", img)
	html = strings.ReplaceAll(html, "{{ .BandName }}", name)
	return html
}
