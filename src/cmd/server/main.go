package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"os/signal"
	"syscall"

	"groupie-tracker/internal/back"
	"groupie-tracker/internal/utils"
)

//---------------------------------------------------------------------------------------|

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage: ./server <srv_config.json>\n")
		os.Exit(1)
	}

	// 1. Ensure data directory exists
	if err := os.MkdirAll("data", 0755); err != nil {
		fmt.Printf("Failed to create data directory: %v\n", err)
	}

	// 2. Load Cache
	cachePath := "data/cache.json"
	if err := utils.LoadCache(cachePath); err != nil {
		fmt.Printf("Failed to load cache: %v\n", err)
	}

	// 3. Setup Graceful Shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Println("\nShutting down...")
		if err := utils.SaveCache(cachePath); err != nil {
			fmt.Printf("Failed to save cache: %v\n", err)
		} else {
			fmt.Println("Cache saved successfully.")
		}
		os.Exit(0)
	}()

	addr := initSrv(os.Args[1])

	fmt.Printf("server runing on {http://%s}\n", addr)
	err := http.ListenAndServe(addr, nil)
	utils.CheckErr(err)
}

//--------------------------------------------------------------------------------------|

func initSrv(configPath string) string {
	conf, err := loadConfig(configPath)
	utils.CheckErr(err)

	mh, err := back.CreateNewBack(conf.TemplatePath, conf.UpdateTimeout)
	utils.CheckErr(err)

	http.Handle(conf.BrowserSrc, createSrcHandler(conf.BrowserSrc, conf.StaticPath))

	http.Handle(conf.PatternHome, http.HandlerFunc(mh.Home))
	http.Handle(conf.PatternBandInfo, http.HandlerFunc(mh.Card))
	http.Handle("/api/search", http.HandlerFunc(mh.Search))

	return fmt.Sprintf("%s:%d", conf.IP, conf.Port)
}

//--------------------------------------------------------------------------------------|

func loadConfig(filePath string) (*utils.SrvConfig, error) {
	var conf utils.SrvConfig

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(content, &conf); err != nil {
		return nil, err
	}

	return &conf, nil
}

//--------------------------------------------------------------------------------------|

func createSrcHandler(browserSrc, staticPath string) http.Handler {
	srcHandler := http.FileServer(http.Dir(staticPath))
	srcHandler = http.StripPrefix(browserSrc, srcHandler)

	return srcHandler
}
