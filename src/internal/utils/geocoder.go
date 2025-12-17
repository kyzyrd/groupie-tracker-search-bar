package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

//--------------------------------------------------------------------------------------|

type MapToolkitGeocodeResult []struct {
	DisplayPlace string `json:"display_name"`
	Lat          string `json:"lat"`
	Lon          string `json:"lon"`
}

type safeCache struct {
	sync.RWMutex
	data map[string]Coordinate
}

var cache = safeCache{
	data: make(map[string]Coordinate),
}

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

func LoadCache(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	cache.Lock()
	defer cache.Unlock()

	if err := json.Unmarshal(data, &cache.data); err != nil {
		return err
	}
	fmt.Printf("Loaded %d locations from cache\n", len(cache.data))
	return nil
}

func SaveCache(path string) error {
	cache.RLock()
	data, err := json.MarshalIndent(cache.data, "", "  ")
	cache.RUnlock()
	if err != nil {
		return err
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, path)
}

//--------------------------------------------------------------------------------------|

func GeocodeLocation(location string) (lat, lon float64, err error) {
	cache.RLock()
	if coord, ok := cache.data[location]; ok {
		cache.RUnlock()
		return coord.Lat, coord.Lon, nil
	}
	cache.RUnlock()

	queries := normalizeLocation(location)
	var lastErr error
	client := &http.Client{Timeout: 10 * time.Second}

	wait := 1100 * time.Millisecond

	for _, query := range queries {
		var err error
		var lat, lon float64

		lat, lon, err = func(q string) (float64, float64, error) {
			baseURL := "https://nominatim.openstreetmap.org/search"
			params := url.Values{}
			params.Set("q", q)
			params.Set("format", "json")
			params.Set("limit", "1")

			req, err := http.NewRequest("GET", baseURL+"?"+params.Encode(), nil)
			if err != nil {
				return 0, 0, fmt.Errorf("failed to create request: %v", err)
			}

			req.Header.Add("User-Agent", "GroupieTracker/1.0 (study-project)")

			resp, err := client.Do(req)
			if err != nil {
				return 0, 0, fmt.Errorf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusTooManyRequests {
				return 0, 0, fmt.Errorf("429 Too Many Requests")
			}
			if resp.StatusCode != http.StatusOK {
				return 0, 0, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
			}

			var result MapToolkitGeocodeResult
			if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
				return 0, 0, fmt.Errorf("error decoding JSON response: %v", err)
			}

			if len(result) > 0 {
				lat, err := parseCoordinate(result[0].Lat)
				if err != nil {
					return 0, 0, fmt.Errorf("error parsing latitude: %v", err)
				}
				lon, err := parseCoordinate(result[0].Lon)
				if err != nil {
					return 0, 0, fmt.Errorf("error parsing longitude: %v", err)
				}
				return lat, lon, nil
			}

			return 0, 0, fmt.Errorf("Nominatim returned no coordinates")
		}(query)

		if err == nil {
			cache.Lock()
			cache.data[location] = Coordinate{Lat: lat, Lon: lon}
			cache.Unlock()
			return lat, lon, nil
		}

		lastErr = err

		if strings.Contains(err.Error(), "429") {
			wait *= 2
		}

		time.Sleep(wait)
	}

	if lastErr != nil {
		return 0, 0, fmt.Errorf("geocoding failed for location '%s'. Last error: %v", location, lastErr)
	}

	return 0, 0, fmt.Errorf("geocoding failed for location: %s", location)
}

//--------------------------------------------------------------------------------------|

func normalizeLocation(location string) []string {
	lowerLoc := strings.ToLower(location)
	if alias, ok := locationAliases[lowerLoc]; ok {
		return []string{alias, FormatLocation(location)}
	}

	queries := []string{}

	query := FormatLocation(location)
	queries = append(queries, query)

	query2 := FormatLocation(location)
	if query2 != query {
		queries = append(queries, query2)
	}

	parts := strings.FieldsFunc(location, func(r rune) bool {
		return r == '-' || r == '_'
	})
	if len(parts) > 0 && parts[0] != location {
		cityName := FormatLocation(parts[0])
		queries = append(queries, cityName)
	}

	return queries
}

//--------------------------------------------------------------------------------------|

func parseCoordinate(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}
