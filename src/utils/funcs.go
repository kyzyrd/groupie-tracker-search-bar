package utils

import (
	"encoding/json"
	"log"
	"net/http"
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

func updateBase() {

}
