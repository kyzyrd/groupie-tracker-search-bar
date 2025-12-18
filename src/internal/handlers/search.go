package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// SearchResult — структура для JSON-ответа, группирующая результаты по категориям.
type SearchResult struct {
	Value string `json:"value"` // То, что отобразится в списке
	Type  string `json:"type"`  // Категория: "Band", "Member", "Location", etc.
	ID    int    `json:"id"`    // ID группы для перехода
}

// Search обрабатывает AJAX-запросы и возвращает список совпадений в формате JSON.
func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(r.URL.Query().Get("q"))
	if query == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]SearchResult{})
		return
	}

	allBands := h.service.GetBands()
	var results []SearchResult

	for _, band := range allBands {
		// 1. Поиск по названию группы
		if strings.Contains(strings.ToLower(band.Name), query) {
			results = append(results) // Пример добавления в результат ниже
			results = append(results, SearchResult{
				Value: band.Name,
				Type:  "artist/band",
				ID:    band.ID,
			})
		}

		// 2. Поиск по участникам
		for _, member := range band.Members {
			if strings.Contains(strings.ToLower(member), query) {
				results = append(results, SearchResult{
					Value: member,
					Type:  "member",
					ID:    band.ID,
				})
			}
		}

		// 3. Поиск по дате создания
		if strings.Contains(strconv.Itoa(band.CreationDate), query) {
			results = append(results, SearchResult{
				Value: strconv.Itoa(band.CreationDate),
				Type:  "creation date",
				ID:    band.ID,
			})
		}

		// 4. Поиск по первому альбому
		if strings.Contains(strings.ToLower(band.FirstAlbum), query) {
			results = append(results, SearchResult{
				Value: band.FirstAlbum,
				Type:  "first album date",
				ID:    band.ID,
			})
		}

		// 5. Поиск по локациям
		for _, loc := range band.Locations {
			if strings.Contains(strings.ToLower(loc), query) {
				results = append(results, SearchResult{
					Value: loc,
					Type:  "location",
					ID:    band.ID,
				})
			}
		}
	}

	// Отправляем JSON ответ
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		h.error(w, http.StatusInternalServerError, "JSON encoding error")
	}
}
