package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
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

func CallCrawlAPI(ctx context.Context, url string) (string, error) {
	Crawl4AIUrl := os.Getenv("Crawl4AIUrl")

	payload := CrawlRequest{
		Urls: []string{url},
	}
	jsonBody, _ := json.Marshal(payload)

	body, err := crawlClient.Post(ctx, Crawl4AIUrl, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func CallCrawlAPIWithLLM(ctx context.Context, targetURL string) (string, error) {
	base := os.Getenv("Crawl4AILLMUrl")
	encodedTarget := url.PathEscape(targetURL)
	apiURL := base + encodedTarget

	parsedURL, err := url.Parse(apiURL)
	if err != nil {
		return "", err
	}

	q := parsedURL.Query()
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
	parsedURL.RawQuery = q.Encode()

	body, err := llmClient.Get(ctx, parsedURL.String())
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
