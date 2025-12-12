package back

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"groupie-tracker/internal/utils"
)

//--------------------------------------------------------------------------------------|

func generateRapidAPIStaticMapURL(coords map[string]struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}, rapidApiKey string) string {
	if len(coords) == 0 || rapidApiKey == "" {
		return ""
	}

	markers := []string{}
	for _, coord := range coords {
		marker := fmt.Sprintf("%.4f,%.4f", coord.Lat, coord.Lon)
		markers = append(markers, marker)
	}

	if len(markers) == 0 {
		return ""
	}

	baseURL := "https://google-map-place-api.p.rapidapi.com/maps/api/staticmap"
	params := url.Values{}

	params.Set("size", "800x400")
	params.Set("scale", "2")

	params.Set("markers", "color:red|"+strings.Join(markers, "|"))

	return baseURL + "?" + params.Encode()
}

//--------------------------------------------------------------------------------------|

func (h *_Back) fetchMapImageFromRapidAPI(coords map[string]struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}, rapidApiKey, rapidApiHost string) ([]byte, error) {
	if len(coords) == 0 || rapidApiKey == "" {
		return nil, fmt.Errorf("invalid parameters")
	}

	markers := []string{}
	for _, coord := range coords {
		marker := fmt.Sprintf("%.4f,%.4f", coord.Lat, coord.Lon)
		markers = append(markers, marker)
	}

	if len(markers) == 0 {
		return nil, fmt.Errorf("no valid markers")
	}

	baseURL := "https://google-map-place-api.p.rapidapi.com/maps/api/staticmap"
	params := url.Values{}
	params.Set("size", "800x400")
	params.Set("scale", "2")
	params.Set("markers", "color:red|"+strings.Join(markers, "|"))

	fullURL := baseURL + "?" + params.Encode()

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Add("x-rapidapi-key", rapidApiKey)
	req.Header.Add("x-rapidapi-host", rapidApiHost)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}

//--------------------------------------------------------------------------------------|

func generateGoogleMapsSearchURL(coords map[string]struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}) string {
	if len(coords) == 0 {
		return ""
	}

	for _, coord := range coords {
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%.4f,%.4f", coord.Lat, coord.Lon)
	}

	return ""
}

//--------------------------------------------------------------------------------------|

func (h *_Back) Card(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery == "" {
		h.error(w, http.StatusNotFound, "Unknown group")
		return
	}

	bandName := r.FormValue("bandName")
	if bandName == "" {
		h.error(w, http.StatusBadRequest, "Bad Request")
		return
	}

	band, err := h.getBand(bandName)
	if err != nil {
		h.error(w, http.StatusNotFound, "Band not found")
		return
	}

	staticMapURL := generateRapidAPIStaticMapURL(band.Coordinates, h._rapidApiKey)

	templateData := struct {
		utils.Band
		RapidApiKey   string
		StaticMapURL  string
		GoogleMapsURL string
	}{
		Band:          band,
		RapidApiKey:   h._rapidApiKey,
		StaticMapURL:  staticMapURL,
		GoogleMapsURL: generateGoogleMapsSearchURL(band.Coordinates),
	}

	if err := h.executeTemplate(w, "bandcard.html", templateData); err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
	}
}
