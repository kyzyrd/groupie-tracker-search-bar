package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//--------------------------------------------------------------------------------------|

type GeoCodeResult struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

var geoCache = make(map[string]struct{ Lat, Lon float64 })

//--------------------------------------------------------------------------------------|

func Geocode(location string) (float64, float64, error) {
	if val, ok := geoCache[location]; ok {
		return val.Lat, val.Lon, nil
	}

	query := strings.ReplaceAll(location, "_", " ")
	query = strings.ReplaceAll(query, "-", ", ")

	apiURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?format=json&q=%s", url.QueryEscape(query))

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return 0, 0, err
	}
	req.Header.Set("User-Agent", "GroupieTracker/1.0")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	var results []GeoCodeResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return 0, 0, err
	}

	if len(results) == 0 {
		return 0, 0, fmt.Errorf("no results found for %s", location)
	}

	var lat, lon float64
	fmt.Sscanf(results[0].Lat, "%f", &lat)
	fmt.Sscanf(results[0].Lon, "%f", &lon)

	res := struct{ Lat, Lon float64 }{lat, lon}
	geoCache[location] = res

	time.Sleep(1100 * time.Millisecond)

	return lat, lon, nil
}
