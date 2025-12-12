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

// generateRapidAPIStaticMapURL creates a Google Static Maps URL using Rapid API
func generateRapidAPIStaticMapURL(coords map[string]struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}, rapidApiKey string) string {
	if len(coords) == 0 || rapidApiKey == "" {
		return ""
	}

	// Build markers parameter - all locations with red markers
	markers := []string{}
	for _, coord := range coords {
		marker := fmt.Sprintf("%.4f,%.4f", coord.Lat, coord.Lon)
		markers = append(markers, marker)
	}

	if len(markers) == 0 {
		return ""
	}

	// RapidAPI Google Maps Static endpoint
	baseURL := "https://google-map-place-api.p.rapidapi.com/maps/api/staticmap"
	params := url.Values{}

	// Set map size and quality
	params.Set("size", "800x400")
	params.Set("scale", "2") // Retina display support

	// Format: markers=color:red|lat1,lon1|lat2,lon2|...
	params.Set("markers", "color:red|"+strings.Join(markers, "|"))

	return baseURL + "?" + params.Encode()
}

// fetchMapImageFromRapidAPI fetches the static map image from RapidAPI
func (h *_Back) fetchMapImageFromRapidAPI(coords map[string]struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}, rapidApiKey, rapidApiHost string) ([]byte, error) {
	if len(coords) == 0 || rapidApiKey == "" {
		return nil, fmt.Errorf("invalid parameters")
	}

	// Build markers for the map
	markers := []string{}
	for _, coord := range coords {
		marker := fmt.Sprintf("%.4f,%.4f", coord.Lat, coord.Lon)
		markers = append(markers, marker)
	}

	if len(markers) == 0 {
		return nil, fmt.Errorf("no valid markers")
	}

	// Construct the RapidAPI URL
	baseURL := "https://google-map-place-api.p.rapidapi.com/maps/api/staticmap"
	params := url.Values{}
	params.Set("size", "800x400")
	params.Set("scale", "2")
	params.Set("markers", "color:red|"+strings.Join(markers, "|"))

	fullURL := baseURL + "?" + params.Encode()

	// Create HTTP request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add RapidAPI headers
	req.Header.Add("x-rapidapi-key", rapidApiKey)
	req.Header.Add("x-rapidapi-host", rapidApiHost)

	// Execute request
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()

	// Check response status
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", res.StatusCode)
	}

	// Read response body (image data)
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}

// generateGoogleMapsSearchURL creates a URL to open Google Maps with concert locations
func generateGoogleMapsSearchURL(coords map[string]struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}) string {
	if len(coords) == 0 {
		return ""
	}

	// For multiple locations, use the first one as the search query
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

	// Generate map URL using RapidAPI
	staticMapURL := generateRapidAPIStaticMapURL(band.Coordinates, h._rapidApiKey)

	// Create template data with band info, API key, and map URLs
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
