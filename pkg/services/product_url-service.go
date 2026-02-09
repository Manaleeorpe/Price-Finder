package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"price_finder/pkg/config"
	"price_finder/pkg/models"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type ParsedURL struct {
	Hostname string
}

func ParseURL(raw string) (*ParsedURL, error) {
	u, err := url.Parse(raw)

	if err != nil {
		return nil, err
	}

	host := u.Hostname()

	return &ParsedURL{
		Hostname: host,
	}, nil

}

func FetchHTML(rawURL string) (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", rawURL, nil)

	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("non-200 status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil

}

func CreateProductUrlService(productURL *models.Product_url) (*models.Product_url, error) {

	// 1️⃣ Safety check
	if config.DB == nil {
		return nil, errors.New("database not initialized")
	}

	rawUrl := productURL.Url

	parsedUrl, err := url.Parse(rawUrl)
	if err != nil {
		return nil, err
	}

	host := parsedUrl.Hostname()

	host = strings.TrimPrefix(host, "www.")

	productURL.Marketplace = host

	if err := config.DB.Create(productURL).Error; err != nil {
		return nil, err
	}

	if err := config.DB.Preload("Product").First(productURL, productURL.ID).Error; err != nil {
		return nil, err
	}

	return productURL, nil

}

func ExtractJSONLD(html string) (*models.Product, bool) {

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))

	if err != nil {
		return nil, false
	}

	var result *models.Product

	doc.Find(`script[type="application/ld+json"]`).EachWithBreak(func(i int, s *goquery.Selection) bool {

		raw := strings.TrimSpace(s.Text())
		if raw == "" {
			return true
		}

		var data interface{}

		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			return true
		}

		switch v := data.(type) {
		case map[string]interface{}:
			if p := parseProductLD(v); p != nil {
				result = p
				return false
			}

		case []interface{}:
			for _, item := range v {
				if obj, ok := item.(map[string]interface{}); //string  →  ANY TYPE
				ok {
					if p := parseProductLD(obj); p != nil {
						result = p
						return false
					}
				}

			}

		}
		return true
	})

	if result != nil {
		return result, true
	}

	return nil, false
}

func parseProductLD(data map[string]interface{}) *models.Product {

	if graph, ok := data["@graph"].([]interface{}); // json LD object has @graph which has product details data[@graph] gives value stored under key @graph

	//is @graph array of interfaces []interface{}

	/*{
	"@context": "https://schema.org",
	"@graph": [
		{
		"@type": "Organization",
		"name": "Amazon"
		},
		{
		"@type": "BreadcrumbList"
		},
		{
		"@type": "Product",
		"name": "Apple Watch",
		"offers": {
			"price": "41999"
		}
		}
	]
	}
	*/

	ok {
		for _, g := range graph { // for each value of the array
			if obj, ok := g.(map[string]interface{}); //string  →  ANY TYPE
			ok {
				if p := parseProductLD(obj); //return when p is found
				p != nil {
					return p
				}
			}
		}
		return nil

	}

	t, ok := data["@type"]
	if !ok {
		return nil
	}

	//@type can be string or array

	switch v := t.(type) { // switching based on type of data
	case string: //"Product"
		if v != "Product" {
			return nil
		}

	case []interface{}: //"@type": ["Product", "SomeOtherType"]
		found := false
		for _, item := range v {

			if obj, ok := item.(string); ok && obj == "Product" {
				found = true
				break
			}

		}
		if !found {
			return nil
		}
	default:
		return nil
	}

	product := &models.Product{}

	if name, ok := data["name"].(string); ok {
		product.Name = strings.TrimSpace(name)
	}

	if offers, ok := data["offers"].(map[string]interface{}); ok {
		if price, ok := offers["price"]; ok {
			product.Price = fmt.Sprint(price)
		}

	}

	if product.Name == "" {
		return nil
	}
	return product

}

func ExtractProductFromDOM(html, site string) *models.Product {
	name := extractNameByDOM(html, site)
	price := extractPriceByDOM(html, site)

	if name == "" || price == "" {
		return nil
	}

	return &models.Product{
		Name:  name,
		Price: price,
	}
}
func GetProductURLByID(ID int64) (*models.Product_url, error) {
	var ProductURL models.Product_url

	err := config.DB.Where("ID = ?", ID).Find(&ProductURL).Error

	if err != nil {
		return nil, err
	}

	err1 := config.DB.Preload("Product").First(&ProductURL, ProductURL.ID).Error

	if err1 != nil {
		return nil, err1
	}

	return &ProductURL, nil
}

func extractNameByDOM(html, site string) string {

	//('amazon.in', 'name', '#productTitle', 1, true)
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))

	if err != nil {
		return ""
	}

	selectors, err := GetDOMSelectors(site, "name")

	//sel - dom selector struct
	if err == nil {
		for _, sel := range selectors {
			text := strings.TrimSpace(doc.Find(sel.SelectorText).First().Text())
			if text != "" {
				return text
			}
		}
	}

	if text := strings.TrimSpace(doc.Find("h1").First().Text()); text != "" {
		return text
	}
	return ""
}

func extractPriceByDOM(html, site string) string {

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	selectors, err := GetDOMSelectors(site, "price")
	if err == nil {
		for _, sel := range selectors {
			text := strings.TrimSpace(doc.Find(sel.SelectorText).First().Text())
			if text != "" {
				return normalizePrice(text)
			}
		}
	}

	return ""
}

func normalizePrice(raw string) string {
	replacer := strings.NewReplacer("₹", "", ",", "", " ", "")
	return replacer.Replace(raw)
}

func GetProductURLByMarketPlaceAndProduct(Marketplace, ProductName string) (*models.Product_url, error) {
	var getProductURL models.Product_url

	err := config.DB.
		Joins("JOIN products ON products.id = product_urls.product_id").
		Where(
			"product_urls.marketplace = ? AND products.name = ?",
			Marketplace,
			ProductName,
		).
		Preload("Product").
		First(&getProductURL).Error

	if err != nil {
		return nil, err
	}

	return &getProductURL, nil

}

func NormalizeName(raw string) string {
	if raw == "" {
		return ""
	}

	name := strings.ToLower(raw)

	junkPhrases := []string{
		"by flipkart",
		"immersive cinematic experience",
		"cinematic experience",
		"eq modes",
		"best in class",
		"new launch",
	}

	for _, j := range junkPhrases {
		name = strings.ReplaceAll(name, j, "")
	}

	replacements := map[string]string{
		"watts":    "w",
		" watt ":   " w ",
		" w ":      " w ",
		"channels": "ch",
		"channel":  "ch",
	}

	for old, newVal := range replacements {
		name = strings.ReplaceAll(name, old, newVal)
	}

	//keeping dots but removing all the other chars
	re := regexp.MustCompile(`[^a-z0-9.\s]`)
	name = re.ReplaceAllString(name, " ")

	seen := make(map[string]bool)
	parts := strings.Fields(name) //[]string{"marq", "thunder", "200", "w"}

	var result []string
	for _, p := range parts {
		if !seen[p] {
			result = append(result, p)
			seen[p] = true
		}
	}

	Normalized := strings.Join(result, " ")

	if len(Normalized) < 5 || len(Normalized) > 120 {
		return ""
	}

	return Normalized

}

func ScrapeProductObject(url string, marketplace string) (*models.Product, error) {

	html, err := FetchHTML(url)
	if err != nil {
		return nil, errors.New("Could not fetch HTML")
	}

	// 1️⃣ JSON-LD
	product, ok := ExtractJSONLD(html)
	if ok && ValidProduct(product) {
		log.Printf("Product extracted by JSON-LD: %s", product.Name)
	}

	// 2️⃣ DOM (original HTML)
	if !ValidProduct(product) {
		product = ExtractProductFromDOM(html, marketplace)
		if ValidProduct(product) {
			log.Printf("Product extracted by DOM: %s", product.Name)
		}
	}

	// 3️⃣ Crawl4AI → DOM
	var crawlHTML string
	if !ValidProduct(product) {

		crawlResp, err := CallCrawlAPI(url)
		if err != nil {
			return nil, errors.New("Crawl4AI failed")
		}

		var crawlData models.CrawlResponse

		if err := json.Unmarshal([]byte(crawlResp), &crawlData); err != nil {
			log.Println("Unmarshal error:", err)
			return nil, errors.New("Invalid Crawl4AI response")
		}

		//fmt.Print(crawlData)

		if !crawlData.Success || len(crawlData.Results) == 0 {
			return nil, errors.New("Crawl4AI returned no results")
		}

		crawlHTML = crawlData.Results[0].HTML

		product = ExtractProductFromDOM(crawlHTML, marketplace)
		if ValidProduct(product) {
			log.Printf("Product extracted by Crawl4AI DOM: %s", product.Name)
		}
	}

	// 4️⃣ Crawl4AI + LLM
	if !ValidProduct(product) {

		crawlLLMResp, err := CallCrawlAPIWithLLM(url)
		if err != nil {
			return nil, errors.New("Crawl4AI + LLM failed")

		}

		product, err = ExtractProductModelFromLLMResponse(crawlLLMResp)
		if err != nil {
			return nil, errors.New("Failed to extract product from LLM response")

		}

		if ValidProduct(product) {
			log.Printf("Product extracted by Crawl4AI + LLM: %s", product.Name)
		}
	}

	/* 5️⃣ Regex (FINAL fallback)
	if !ValidProduct(product) {

		// reuse Crawl4AI HTML if available
		/*crawlResp, err := CallCrawlAPI(createProductUrl.Url)
		if err != nil {
			http.Error(w, "Regex fallback failed", http.StatusBadGateway)
			return
		}

		var crawlData CrawlResponse

		if err := json.Unmarshal([]byte(crawlHTML), &crawlData); err != nil {
			log.Println("Unmarshal error:2", err)
			http.Error(w, "Invalid Crawl4AI response", http.StatusBadGateway)
			return
		}
		//fmt.Print(crawlData)

		if crawlData.Success && len(crawlData.Results) > 0 {
			price := ExtractProductFromRegex(crawlData.Results[0].HTML)
			log.Printf("Price extracted by Regex fallback: %s", price)
		}
	}*/

	// 6️⃣ Final guard
	if !ValidProduct(product) {
		return nil, errors.New("Product not found")

	}

	return product, nil

}

func Tokenize(s string) []string {
	stopwords := map[string]bool{
		"with": true, "and": true, "for": true,
		"the": true, "new": true, "buy": true,
		"online": true, "price": true,
	}

	//add into an array
	tokens := []string{}
	for _, t := range strings.Fields(s) {
		if len(t) > 1 && !stopwords[t] {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

func JaccardSimilarity(a, b string) float64 {
	ta := Tokenize(NormalizeName(a))
	tb := Tokenize(NormalizeName(b))

	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}

	setA := map[string]bool{}
	for _, t := range ta {
		setA[t] = true
	}

	intersection := 0
	union := len(setA)

	for _, t := range tb {
		if setA[t] {
			intersection++
		} else {
			union++
		}
	}

	return float64(intersection) / float64(union)
}

func TextSimilarity(a, b string) float64 {
	return JaccardSimilarity(a, b)
}

func ComputeSimilarityTextOnly(anchorNorm, candidateNorm string) models.SimilarityResult {
	textSim := TextSimilarity(anchorNorm, candidateNorm)

	return models.SimilarityResult{
		Score: textSim,
		Breakdown: models.SimilarityBreakdown{
			TextSimilarity: textSim,
			FinalScore:     textSim,
		},
	}
}
