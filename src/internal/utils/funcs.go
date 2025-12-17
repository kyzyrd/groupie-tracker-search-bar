package utils

import (
	"encoding/json"
	"log"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

func ParseYear(dateStr string) int {
	parts := strings.Split(dateStr, "-")
	if len(parts) == 0 {
		return 0
	}
	yearStr := parts[len(parts)-1]
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		return 0
	}

	return year
}

//--------------------------------------------------------------------------------------|

func Seq(start, end int) []int {
	var s []int
	for i := start; i <= end; i++ {
		s = append(s, i)
	}
	return s
}

//--------------------------------------------------------------------------------------|

func FormatLocation(s string) string {
	r := strings.NewReplacer("_", " ", "-", ", ")
	s = r.Replace(s)

	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			upperW := strings.ToUpper(w)
			if upperW == "USA" || upperW == "UK" || upperW == "UAE" {
				words[i] = upperW
			} else {
				words[i] = strings.ToUpper(string(w[0])) + strings.ToLower(w[1:])
			}
		}
	}
	return strings.Join(words, " ")
}

//--------------------------------------------------------------------------------------|

func Json(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

//--------------------------------------------------------------------------------------|

func CheckErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

//--------------------------------------------------------------------------------------|

func ContainsCaseInsensitive(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
