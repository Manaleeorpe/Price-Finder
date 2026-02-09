package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"price_finder/pkg/models"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type CrawlRequest struct {
	Urls   []string `json:"urls"`
	Format string   `json:"format"`
}

func CallCrawlAPI(url string) (string, error) {
	Crawl4AIUrl := os.Getenv("Crawl4AIUrl")

	payload := CrawlRequest{
		Urls: []string{url},
		//Format: "markdown",
	}

	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(
		"POST",
		Crawl4AIUrl,
		bytes.NewBuffer(jsonBody),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil

}

func CallCrawlAPIWithLLM(targetURL string) (string, error) {
	base := os.Getenv("Crawl4AILLMUrl") // http://localhost:8000/llm/

	encodedTarget := url.PathEscape(targetURL)
	apiURL := base + encodedTarget

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", err
	}

	q := req.URL.Query()
	q.Set("q", `Extract the product name and the FINAL SELLING PRICE only.

	STRICT RULES:
	- Output MUST be a valid JSON object
	- Do NOT include markdown, explanations, or extra text
	- Do NOT include MRP, discounts, or crossed prices
	- Do NOT wrap the JSON in quotes
	- Do NOT return the JSON as a string

	Return ONLY this JSON format:

	{
	"Product_name": "<string>",
	"Product_price": <number>
	}
	`)
	q.Set("s", `{
	"Product_name": "<string>",
	"Product_price": <number>
	}`)
	q.Set("c", "0")
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Accept", "application/json")

	//log.Printf("%s", req.URL.String())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func extractPriceByRegex(text string) string {
	re := regexp.MustCompile(`(₹|Rs\.?|INR)\s?[0-9]{1,3}(?:,[0-9]{3})*`)
	match := re.FindString(text)
	if match != "" {
		return match
	}

	re2 := regexp.MustCompile(`\b[0-9]{1,3}(?:,[0-9]{3})+\b`)
	return re2.FindString(text)
}

func ExtractProductFromRegex(crawlHTML string) string {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(crawlHTML))
	pageText := strings.TrimSpace(doc.Text())
	price := extractPriceByRegex(pageText)
	return price
}

func ExtractProductModelFromLLMResponse(crawlLLMHTML string) (*models.Product, error) {

	//log.Printf("ENTERED ExtractProductModelFromLLMResponse")

	//log.Printf("RAW INPUT STRING: %q", crawlLLMHTML)

	var wrapper models.LLMWrapper
	if err := json.Unmarshal([]byte(crawlLLMHTML), &wrapper); err != nil {
		log.Printf("Wrapper unmarshal failed: %v", err)
		return nil, err
	}

	//log.Printf("WRAPPER ANSWER: %q", wrapper.Answer)

	var result models.ProductLLMresult
	if err := json.Unmarshal([]byte(wrapper.Answer), &result); err != nil {
		log.Printf("Inner JSON unmarshal failed: %v", err)
		return nil, err
	}

	//log.Printf("LLM parsed result: %+v", result)

	if result.ProductName == "" {
		return nil, errors.New("empty product name from LLM")
	}

	return &models.Product{
		Name:  result.ProductName,
		Price: strconv.Itoa(result.ProductPrice),
	}, nil
}
