package back

import (
	"encoding/json"
	"groupie-tracker/internal/utils"
	"net/http"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

type SearchResult struct {
	Text     string `json:"text"`
	Type     string `json:"type"`
	BandName string `json:"bandName"`
	Image    string `json:"image"`
}

//--------------------------------------------------------------------------------------|

func (h *_Back) Search(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := strings.ToLower(r.URL.Query().Get("q"))
	if query == "" {
		json.NewEncoder(w).Encode([]SearchResult{})
		return
	}

	var results []SearchResult

	if err := h._refresher.UpdateBase(); err != nil {
		http.Error(w, "Data not available", http.StatusInternalServerError)
		return
	}

	h._mBase.Lock()
	defer h._mBase.Unlock()

	for _, band := range h._base {
		// 1. Artist/Band Name
		if strings.Contains(strings.ToLower(band.Name), query) {
			results = append(results, SearchResult{
				Text:     band.Name,
				Type:     "artist/band",
				BandName: band.Name,
				Image:    band.Image,
			})
		}

		// 2. Members
		for _, member := range band.Members {
			if strings.Contains(strings.ToLower(member), query) {
				results = append(results, SearchResult{
					Text:     member,
					Type:     "member",
					BandName: band.Name,
					Image:    band.Image,
				})
			}
		}

		// 3. Locations
		for _, loc := range band.Locations {
			formattedLoc := utils.FormatLocation(loc)

			if strings.Contains(strings.ToLower(formattedLoc), query) {
				results = append(results, SearchResult{
					Text:     formattedLoc,
					Type:     "location",
					BandName: band.Name,
					Image:    band.Image,
				})
			}
		}

		// 4. First Album Date
		if strings.Contains(band.FirstAlbum, query) {
			results = append(results, SearchResult{
				Text:     band.FirstAlbum,
				Type:     "first album",
				BandName: band.Name,
				Image:    band.Image,
			})
		}

		// 5. Creation Date
		creationStr := strconv.Itoa(band.CreationDate)
		if strings.Contains(creationStr, query) {
			results = append(results, SearchResult{
				Text:     creationStr,
				Type:     "creation date",
				BandName: band.Name,
				Image:    band.Image,
			})
		}
	}

	if len(results) > 20 {
		results = results[:20]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
