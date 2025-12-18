package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/handlers"
	"groupie-tracker/internal/service"
)

// Config описывает структуру конфигурационного файла
type Config struct {
	IP            string `json:"ip"`
	Port          int    `json:"port"`
	StaticPath    string `json:"staticPath"`
	TemplatePath  string `json:"templatePath"`
	BrowserSrc    string `json:"browserSrc"`
	UpdateTimeout int64  `json:"updateTimeout"`
	CachePath     string `json:"cachePath"`
	ArtistsAPI    string `json:"artists_api"`
	LocationsAPI  string `json:"locations_api"`
	DatesAPI      string `json:"dates_api"`
	RelationAPI   string `json:"relation_api"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <config.json>")
		os.Exit(1)
	}

	cfg, err := loadConfig(os.Args[1])
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	apiCfg := api.APIConfig{
		Artists:   cfg.ArtistsAPI,
		Locations: cfg.LocationsAPI,
		Dates:     cfg.DatesAPI,
		Relation:  cfg.RelationAPI,
	}
	apiClient := api.NewClient(apiCfg)
	geocoder := api.NewGeocoder(cfg.CachePath)

	if err := geocoder.LoadCache(); err != nil {
		log.Printf("Warning: could not load cache: %v", err)
	}

	appService := service.NewRefresher(apiClient, geocoder, cfg.UpdateTimeout, cfg.TemplatePath)

	appService.StartBackgroundUpdate()

	h := handlers.New(appService, cfg.TemplatePath, cfg.BrowserSrc)

	mux := http.NewServeMux()
	mux.Handle(cfg.BrowserSrc, http.StripPrefix(cfg.BrowserSrc, http.FileServer(http.Dir(cfg.StaticPath))))
	mux.HandleFunc("/", h.Home)
	mux.HandleFunc("/band/", h.Card)
	mux.HandleFunc("/api/search", h.Search)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf("%s:%d", cfg.IP, cfg.Port)
		fmt.Printf("Server starting on http://%s\n", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-stop
	fmt.Println("\nShutting down... Saving cache...")
	if err := geocoder.SaveCache(); err != nil {
		log.Printf("Error saving cache: %v", err)
	}
	fmt.Println("Done.")
}

func loadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(file, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
