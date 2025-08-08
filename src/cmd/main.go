package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"groupie-tracker/internal/masterhandler"
	"groupie-tracker/internal/utils"
)

//---------------------------------------------------------------------------------------|

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage: ./server <srv_config.json>\n")
		os.Exit(1)
	}

	addr := initSrv(os.Args[1])

	fmt.Printf("server runing on {http://%s}\n", addr)
	err := http.ListenAndServe(addr, nil)
	utils.CheckErr(err)
}

// ---------------------------------------------------------------------------------------|

func initSrv(configPath string) string {
	conf, err := loadConfig(configPath)
	utils.CheckErr(err)

	mh, err := masterhandler.CreateNewMasterHandler(conf.TemplatePath, conf.UpdateTimeout)
	utils.CheckErr(err)

	http.Handle(conf.BrowserSrc, createSrcHandler(conf.BrowserSrc, conf.StaticPath))

	http.Handle("/", masterhandler.RecoverMiddleware(http.HandlerFunc(mh.Home)))
	http.Handle("/fullcard/", masterhandler.RecoverMiddleware(http.HandlerFunc(mh.Card)))

	return fmt.Sprintf("%s:%d", conf.IP, conf.Port)
}

// ---------------------------------------------------------------------------------------|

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

// ---------------------------------------------------------------------------------------|

func createSrcHandler(browserSrc, staticPath string) http.Handler {
	srcHandler := http.FileServer(http.Dir(staticPath))
	srcHandler = http.StripPrefix(browserSrc, srcHandler)

	return srcHandler
}
