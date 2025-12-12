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

var locationAliases = map[string]string{
	"willemstad-netherlands_antilles": "Willemstad, Curaçao",
	"netherlands_antilles":            "Curaçao",
	"curacao":                         "Curaçao",

	"saint_louis-usa":         "St. Louis, Missouri, USA",
	"saint_petersburg-russia": "St. Petersburg, Russia",
	"new_york-usa":            "New York City, USA",
	"los_angeles-usa":         "Los Angeles, California, USA",
	"san_francisco-usa":       "San Francisco, California, USA",

	"london-uk":     "London, United Kingdom",
	"manchester-uk": "Manchester, United Kingdom",
	"birmingham-uk": "Birmingham, United Kingdom",

	"tokyo-japan":            "Tokyo, Japan",
	"paris-france":           "Paris, France",
	"berlin-germany":         "Berlin, Germany",
	"moscow-russia":          "Moscow, Russia",
	"sydney-australia":       "Sydney, Australia",
	"melbourne":              "Melbourne, Australia",
	"rio_de_janeiro-brazil":  "Rio de Janeiro, Brazil",
	"sao_paulo-brazil":       "São Paulo, Brazil",
	"buenos_aires-argentina": "Buenos Aires, Argentina",
	"mexico_city-mexico":     "Mexico City, Mexico",
}

//--------------------------------------------------------------------------------------|

func formatLocationName(s string) string {
	words := strings.Fields(s)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
		}
	}
	return strings.Join(words, " ")
}

//--------------------------------------------------------------------------------------|

func normalizeLocation(location string) []string {
	lowerLoc := strings.ToLower(location)
	if alias, ok := locationAliases[lowerLoc]; ok {
		return []string{alias, formatLocationName(location)}
	}

	queries := []string{}

	query := strings.ReplaceAll(location, "_", " ")
	query = strings.ReplaceAll(query, "-", ", ")
	query = formatLocationName(query)
	queries = append(queries, query)

	query2 := strings.ReplaceAll(location, "_", " ")
	query2 = strings.ReplaceAll(query2, "-", " ")
	query2 = formatLocationName(query2)
	if query2 != query {
		queries = append(queries, query2)
	}

	parts := strings.FieldsFunc(location, func(r rune) bool {
		return r == '-' || r == '_'
	})
	if len(parts) > 0 && parts[0] != location {
		cityName := formatLocationName(parts[0])
		queries = append(queries, cityName)
	}

	return queries
}

//--------------------------------------------------------------------------------------|

func Geocode(location string) (float64, float64, error) {
	if val, ok := geoCache[location]; ok {
		return val.Lat, val.Lon, nil
	}

	queries := normalizeLocation(location)

	var lastError error
	for i, query := range queries {
		lat, lon, err := geocodeQuery(query)
		if err == nil {
			geoCache[location] = struct{ Lat, Lon float64 }{lat, lon}

			fmt.Printf("✓ Geocoded %s → %s (%.4f, %.4f)\n", location, query, lat, lon)

			return lat, lon, nil
		}
		lastError = err

		if i < len(queries)-1 {
			time.Sleep(1100 * time.Millisecond)
		}
	}
	fmt.Printf("⚠ Geocode failed for %s (tried %d variations)\n", location, len(queries))

	if lastError != nil {
		return 0, 0, fmt.Errorf("geocoding failed for %s after trying %d variations, last error: %w", location, len(queries), lastError)
	}
	return 0, 0, fmt.Errorf("no results found for %s (tried: %s)", location, strings.Join(queries, ", "))
}

//--------------------------------------------------------------------------------------|

func geocodeQuery(query string) (float64, float64, error) {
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
		return 0, 0, fmt.Errorf("no results found for %s", query)
	}

	var lat, lon float64
	fmt.Sscanf(results[0].Lat, "%f", &lat)
	fmt.Sscanf(results[0].Lon, "%f", &lon)

	return lat, lon, nil
}
