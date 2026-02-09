package utils

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
)

func ParseBody(r *http.Request, x interface{}) { // x will be the pointer to the struct which matches the request body
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		return
	}

	// Unmarshal the JSON body into the provided interface
	if err := json.Unmarshal(body, x); err != nil {
		return
	}
}

func ParsePriceToFloat(price string) (float64, error) {
	// Remove currency symbols and text
	clean := strings.ReplaceAll(price, "₹", "")
	clean = strings.ReplaceAll(clean, "Rs.", "")
	clean = strings.ReplaceAll(clean, ",", "")
	clean = strings.TrimSpace(clean)

	return strconv.ParseFloat(clean, 64)
}
