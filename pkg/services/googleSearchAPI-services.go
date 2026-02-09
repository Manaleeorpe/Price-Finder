package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"price_finder/pkg/models"
	"strings"

	"github.com/serpapi/serpapi-golang"
)

func CallGoogleSearchAPI(productName string, page string) (map[string]interface{}, error) {

	setting := serpapi.NewSerpApiClientSetting(os.Getenv("SERPAPI_KEY"))
	setting.Engine = "google"
	// initialize the client
	client := serpapi.NewClient(setting)
	parameter := map[string]string{
		"q":             productName,
		"location":      "India",
		"google_domain": "google.co.in",
		"start":         page,
		"hl":            "hi",
		"gl":            "in",
	}
	results, err := client.Search(parameter)

	if err != nil {
		return nil, err
	}

	return results, nil
}

func ParseGoogleSearchResults(results map[string]interface{}) ([]models.GoogleOrganicResult, error) {

	organicRaw, ok := results["organic_results"] //map
	if !ok {
		return nil, errors.New("Organic_results not found")
	}

	//array of interface{} to JSON
	organicJSON, err := json.Marshal(organicRaw)
	if err != nil {
		return nil, err
	}

	//JSON to stuct
	var organic_results []models.GoogleOrganicResult
	if err := json.Unmarshal(organicJSON, &organic_results); err != nil {
		return nil, err
	}
	fmt.Print(len(organic_results))

	return organic_results, nil
}

func RemoveDuplicateLinks(res []models.GoogleOrganicResult) []models.GoogleOrganicResult {

	seen := make(map[string]bool) // make for writting to the map

	var filteredRes []models.GoogleOrganicResult

	for _, o := range res {
		if !seen[o.Link] {
			seen[o.Link] = true
			filteredRes = append(filteredRes, o)
		}

	}

	return filteredRes

}

func IsLikelyProductURL(rawURL string) bool {
	u, err := url.Parse(rawURL)

	if err != nil {
		return false
	}

	path := strings.ToLower(u.Path) ///users/123/profile
	domain := strings.ToLower(u.Host)

	blockedHosts := []string{
		"gsmarena.com",
		"beebom.com",
		"pricehistory.app",
		"pinterest.com",
		"reddit.com",
		"youtube.com",
	}

	for _, b := range blockedHosts {
		if strings.Contains(domain, b) {
			return false
		}
	}

	blocked := []string{
		// navigation / listing
		"collection", "collections",
		"category", "categories",
		"search", "results",
		"listing", "listings",
		"page", "pages",
		"tag", "tags", "pinterest",

		"review",
		"reviews",
		"spec",
		"specs",
		"specification",
		"compare",
		"comparison",
		"vs",
		"price-history",
		"pricehistory",
		"news",
		"article",
		"blog",
		"guide",

		/* filters / browsing
		"filter", "filters",
		"sort", "sorting",

		// user / ugc
		"user", "users",
		"profile", "profiles",
		"account", "accounts",
		"board", "boards",
		"pin", "pins",
		"post", "posts",

		// editorial / content
		"blog", "blogs",
		"article", "articles",
		"story", "stories",
		"news",

		// inspiration / discovery
		"ideas", "inspiration",
		"lookbook", "gallery",

		// misc non-product
		"about", "help", "support",
		"faq", "contact",*/
	}

	for _, b := range blocked {
		if strings.Contains(path, b) {
			return false
		}
	}

	return true

}

func FilterByURLStructure(res []models.GoogleOrganicResult) []models.GoogleOrganicResult {

	var filteredRes []models.GoogleOrganicResult

	for _, r := range res {
		if IsLikelyProductURL(r.Link) {
			filteredRes = append(filteredRes, r)

		}

	}

	return filteredRes
}

//u.Host
//url.Parse

//get all the links hosts filter based on duplicates
//create a googleorganic result object

func GroupByDomain(res []models.GoogleOrganicResult) []models.GoogleOrganicResult {

	best := make(map[string]models.GoogleOrganicResult)

	for _, r := range res {
		u, err := url.Parse(r.Link)

		if err != nil {
			continue
		}

		domain := u.Host

		if _, exists := best[domain]; !exists {
			best[domain] = r
		}

	}

	var filteredRes []models.GoogleOrganicResult

	for _, b := range best {
		filteredRes = append(filteredRes, b)
	}

	return filteredRes

}
