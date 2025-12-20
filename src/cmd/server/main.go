package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/handlers"
	"groupie-tracker/internal/service"
)

//--------------------------------------------------------------------------------------|

type Config struct {
	Port          int           `json:"port"`
	StaticDir     string        `json:"staticPath"`
	TmplPath      string        `json:"templatePath"`
	StaticPrefix  string        `json:"browserSrc"`
	UpdateTimeout time.Duration `json:"updateTimeout"`
	CachePath     string        `json:"cachePath"`
	API           api.APIConfig `json:"api_urls"`
}

//--------------------------------------------------------------------------------------|

func main() {
	cfg, err := loadConfig("configs/config.json")
	if err != nil {
		log.Fatalf("Critical: failed to load config: %v", err)
	}

	apiClient := api.NewClient(cfg.API)
	geocoder := api.NewGeocoder(cfg.CachePath)
	refresher := service.NewRefresher(apiClient, geocoder)

	server, err := setupServer(refresher, cfg)
	if err != nil {
		log.Fatalf("Critical: failed to setup server: %v", err)
	}

	go func() {
		log.Println("Initializing data and cache in background...")
		if err := geocoder.LoadCache(); err != nil {
			log.Printf("Warning: cache load failed: %v", err)
		}
		if err := refresher.RefreshAll(); err != nil {
			log.Printf("Error: initial data refresh failed: %v", err)
		}
		log.Println("Data initialization complete.")
	}()

	go func() {
		log.Printf("Server starting on http://localhost:%d", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	if err := geocoder.SaveCache(); err != nil {
		log.Printf("Error saving cache: %v", err)
	}

	log.Println("Server stopped.")
}

//--------------------------------------------------------------------------------------|

func loadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(file, &cfg); err != nil {
		return nil, fmt.Errorf("could not parse config JSON: %w", err)
	}

	return &cfg, nil
}

//--------------------------------------------------------------------------------------|

func setupServer(r *service.Refresher, cfg *Config) (*http.Server, error) {
	h, err := handlers.New(r, cfg.TmplPath, cfg.StaticPrefix)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir(cfg.StaticDir))
	mux.Handle(cfg.StaticPrefix, http.StripPrefix(cfg.StaticPrefix, fileServer))

	mux.HandleFunc("/", h.Home)
	mux.HandleFunc("/band", h.Card)
	mux.HandleFunc("/api/search", h.Search)

	return &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}, nil
}
