package back

import (
	"fmt"
	"net/http"
	"net/url"

	"groupie-tracker/internal/utils"
)

//--------------------------------------------------------------------------------------|

func generateRapidAPIStaticMapURL(coords map[string]utils.Coordinate, rapidApiKey string) string {
	if len(coords) == 0 || rapidApiKey == "" {
		return ""
	}

	first := true
	centerCoord := ""

	baseURL := "https://maptoolkit.p.rapidapi.com/staticmap"

	params := url.Values{}

	params.Set("rapidapi-key", rapidApiKey)
	params.Set("size", "800x400")
	params.Set("maptype", "terrain")
	params.Set("format", "webp")

	for _, coord := range coords {
		latLon := fmt.Sprintf("%.4f,%.4f", coord.Lat, coord.Lon)

		if first {
			centerCoord = latLon
			params.Set("center", centerCoord)
			params.Set("zoom", "10")
			first = false
		}

		marker := fmt.Sprintf("color:FF0000|anchor:bottom|center:%s", latLon)
		params.Add("marker", marker)
	}

	if len(centerCoord) == 0 {
		return ""
	}

	return baseURL + "?" + params.Encode()
}

//--------------------------------------------------------------------------------------|

func generateGoogleMapsSearchURL(bandName string, coords map[string]utils.Coordinate) string {
	if len(coords) == 0 {
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%s", url.QueryEscape(bandName))
	}

	for _, coord := range coords {
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%f,%f", coord.Lat, coord.Lon)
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

	for _, loc := range band.Locations {
		if _, exists := band.Coordinates[loc]; !exists {
			lat, lon, _ := utils.GeocodeLocation(loc)
			band.Coordinates[loc] = utils.Coordinate{Lat: lat, Lon: lon}
		}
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
		GoogleMapsURL: generateGoogleMapsSearchURL(bandName, band.Coordinates),
	}

	if err := h.executeTemplate(w, "bandcard.html", templateData); err != nil {
		h.error(w, http.StatusInternalServerError, "Failed to render template")
	}
}
