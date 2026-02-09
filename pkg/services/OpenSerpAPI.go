package services

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
)

type OpenSerpResult struct {
	Rank        int    `json:"rank"`
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Ad          bool   `json:"ad"`
}

func CallOpenSerpAPI(productName string) ([]OpenSerpResult, error) {
	OpenSerpUrl := os.Getenv("OpenSerpUrl")

	req, err := http.NewRequest(
		"GET",
		OpenSerpUrl,
		nil,
	)

	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Set("text", productName)
	q.Set("lang", "EN")
	q.Set("limit", "50")

	req.URL.RawQuery = q.Encode()
	log.Println(req.URL.String())

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close() // body -> []byte
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	//log.Println("OpenSerp raw response:", string(body))
	var results []OpenSerpResult

	if err := json.Unmarshal(body, &results); err != nil {
		return nil, err
	}

	return results, nil

}
