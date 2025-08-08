package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

// ---------------------------------------------------------------------------------------|

func GetAPI(url string, data any) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(data); err != nil {
		return err
	}

	return nil
}

// ---------------------------------------------------------------------------------------|

func CheckErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
