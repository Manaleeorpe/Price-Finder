package services

import (
	"context"
	"encoding/json"
	"log"
	"net/url"
	"price_finder/pkg/cache"
	"price_finder/pkg/config"
	"price_finder/pkg/models"
	"strings"
)

var ScraperCache = cache.NewCacheFromEnv()

var knownMarketplaces = []string{
	"amazon.in",
	"flipkart.com",
	"croma.com",
	"reliancedigital.in",
	"vijaysales.com",
}

type scrapeTask struct {
	marketplace string
	url         string
}

type scrapeResult struct {
	marketplace string
	product     *models.Product
	url         string
	err         error
}

// resolveMarketplaceURLs fires one SerpAPI call and maps results to known marketplace domains.
func resolveMarketplaceURLs(query string) (map[string]string, error) {
	raw, err := CallGoogleSearchAPI(query, "0")
	if err != nil {
		return nil, err
	}

	organic, err := ParseGoogleSearchResults(raw)
	if err != nil {
		return nil, err
	}

	grouped := GroupByDomain(FilterByURLStructure(RemoveDuplicateLinks(organic)))

	found := make(map[string]string)
	for _, result := range grouped {
		u, err := url.Parse(result.Link)
		if err != nil {
			continue
		}
		host := strings.TrimPrefix(u.Hostname(), "www.")
		for _, m := range knownMarketplaces {
			if host == m {
				found[m] = result.Link
				break
			}
		}
	}
	return found, nil
}

// dbFallbackURL checks the DB for an existing product URL for a marketplace using a partial name match.
func dbFallbackURL(marketplace, query string) string {
	var productURL models.Product_url
	err := config.DB.
		Joins("JOIN products ON products.id = product_urls.product_id").
		Where("product_urls.marketplace = ? AND products.name ILIKE ?",
			marketplace, "%"+query+"%").
		Preload("Product").
		First(&productURL).Error
	if err != nil {
		return ""
	}
	return productURL.Url
}

func scrapeWithCache(ctx context.Context, t scrapeTask) scrapeResult {
	if cached, ok := ScraperCache.Get(t.url); ok {
		var p models.Product
		if err := json.Unmarshal(cached, &p); err == nil {
			log.Printf("[search] cache hit for %s", t.marketplace)
			return scrapeResult{marketplace: t.marketplace, product: &p, url: t.url}
		}
	}

	log.Printf("[search] cache miss — scraping %s", t.marketplace)
	p, err := ScrapeProductObject(ctx, t.url, t.marketplace)
	if err != nil {
		log.Printf("[search] %s failed after all retries: %v", t.marketplace, err)
		return scrapeResult{marketplace: t.marketplace, url: t.url, err: err}
	}

	if data, err := json.Marshal(p); err == nil {
		ScraperCache.Set(t.url, data)
	}

	return scrapeResult{marketplace: t.marketplace, product: p, url: t.url}
}

// SearchProducts resolves product URLs across all known marketplaces, scrapes them concurrently
// via the resilience layer, and returns partial results with a degraded flag if any source fails.
func SearchProducts(ctx context.Context, query string) (*models.SearchResponse, error) {
	urlMap, err := resolveMarketplaceURLs(query)
	if err != nil {
		log.Printf("[search] SerpAPI failed, falling back to DB only: %v", err)
		urlMap = make(map[string]string)
	}

	for _, m := range knownMarketplaces {
		if _, ok := urlMap[m]; !ok {
			if u := dbFallbackURL(m, query); u != "" {
				log.Printf("[search] DB fallback found URL for %s", m)
				urlMap[m] = u
			}
		}
	}

	var tasks []scrapeTask
	var failedSources []string

	for _, m := range knownMarketplaces {
		if u, ok := urlMap[m]; ok {
			tasks = append(tasks, scrapeTask{marketplace: m, url: u})
		} else {
			log.Printf("[search] no URL resolved for %s — marking as failed source", m)
			failedSources = append(failedSources, m)
		}
	}

	resultsCh := make(chan scrapeResult, len(tasks))

	for _, t := range tasks {
		t := t
		go func() {
			select {
			case <-ctx.Done():
				log.Printf("[search] context cancelled before scraping %s", t.marketplace)
				resultsCh <- scrapeResult{marketplace: t.marketplace, err: ctx.Err()}
				return
			default:
			}
			resultsCh <- scrapeWithCache(ctx, t)
		}()
	}

	resp := &models.SearchResponse{
		Degraded:      len(failedSources) > 0,
		FailedSources: failedSources,
	}

	for range tasks {
		r := <-resultsCh
		if r.err != nil {
			resp.Degraded = true
			resp.FailedSources = append(resp.FailedSources, r.marketplace)
			continue
		}
		resp.Products = append(resp.Products, models.ProductMatch{
			Name:        r.product.Name,
			Price:       r.product.Price,
			Marketplace: r.marketplace,
			URL:         r.url,
		})
	}

	log.Printf("[search] done — %d products, degraded=%v, failed=%v, cache_hit_rate=%.2f",
		len(resp.Products), resp.Degraded, resp.FailedSources, ScraperCache.HitRate())

	return resp, nil
}
