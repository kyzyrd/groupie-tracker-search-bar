package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// ---------------------------------------------------------------------------------------|

func GetAPI(url string, data any) {
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(data); err != nil {
		log.Fatal(err)
	}
}

// ---------------------------------------------------------------------------------------|

func CheckErr(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
