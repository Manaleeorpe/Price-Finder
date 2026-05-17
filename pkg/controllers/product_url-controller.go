package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"price_finder/pkg/models"
	"price_finder/pkg/services"
	"price_finder/pkg/utils"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type CrawlResponse struct {
	Success bool `json:"success"`
	Results []struct {
		URL  string `json:"url"`
		HTML string `json:"html"`
	} `json:"results"`
}

func CheckProductPrice(w http.ResponseWriter, r *http.Request) {

	createProductUrl := &models.Product_url{}
	utils.ParseBody(r, createProductUrl)

	parsed, _ := url.Parse(createProductUrl.Url)
	createProductUrl.Marketplace = strings.TrimPrefix(parsed.Hostname(), "www.")

	product, err := services.ScrapeProductObject(r.Context(), createProductUrl.Url, createProductUrl.Marketplace)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//adding the context

	// 4️⃣ Save Product

	//check if product exists
	existingProduct, err := services.GetProductByName(product.Name)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {

			// Product does NOT exist → create it
			existingProduct, err = services.CreateProductService(product)
			if err != nil {
				http.Error(w, "Could not create product", http.StatusInternalServerError)
				return
			}

		} else {
			// Some real DB error
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	// At this point existingProduct is guaranteed to exist

	//createProductUrl.ProductID = product.ID
	createProductUrl.ProductID = existingProduct.ID

	// 6️⃣ Save Product URL

	existingURL, err := services.GetProductURLByMarketPlaceAndProduct(
		createProductUrl.Marketplace,
		existingProduct.Name,
	)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			existingURL, err = services.CreateProductUrlService(createProductUrl)
			if err != nil {
				http.Error(w, "Could not create product URL", http.StatusInternalServerError)
				return
			}
		} else {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
	}

	//add price

	price := &models.Prices{}

	price.PriceString = existingProduct.Price
	floatPrice, err := utils.ParsePriceToFloat(existingProduct.Price)
	if err != nil {
		http.Error(w, "Could not convert price into float64", http.StatusBadRequest)
		return
	}
	price.Price = floatPrice
	price.ProductUrlID = existingURL.ID
	price.UpdatedAt = time.Now()

	//if price already present for the url just upate the updated at
	price, err = services.AddNewProductPrice(price)
	if err != nil {
		http.Error(w, "Error adding price", http.StatusBadRequest)
		return
	}

	// 7️⃣ Respond
	res, _ := json.Marshal(existingURL)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)

}

func ShowOtherSimilarProducts(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	ID := vars["ID"]

	ProductURLID, err := strconv.ParseInt(ID, 0, 0)

	if err != nil {
		http.Error(w, "Error while parsing productURLID", http.StatusBadRequest)
	}

	//get product
	Product_URL, err := services.GetProductURLByID(ProductURLID)
	product := Product_URL.Product

	//normalize the name
	rawName := Product_URL.Product.Name
	normalizedName := services.NormalizeName(rawName)

	if normalizedName == "" {
		http.Error(w, "Could not normalize name", http.StatusBadRequest)
		return
	}

	var TotalRes []models.GoogleOrganicResult
	for i := 0; i < 5; i++ {
		result, err := services.CallGoogleSearchAPI(normalizedName, strconv.Itoa(i))

		if err != nil {
			http.Error(w, "Error while calling GoogleSearch api", http.StatusBadRequest)
			return
		}

		//fmt.Println(result)

		organic_results, err := services.ParseGoogleSearchResults(result)
		if err != nil {
			http.Error(w, "Error while parsing GoogleSearch api", http.StatusBadRequest)
			return
		}

		TotalRes = append(TotalRes, organic_results...)
	}

	fmt.Print("Before Removing duplicates", len(TotalRes))
	//remove duplicates
	FilteredDups := services.RemoveDuplicateLinks(TotalRes)

	fmt.Print("After Removing duplicates", len(FilteredDups))

	//remove invalid URLS based on keywords

	FilteredByKeywords := services.FilterByURLStructure(FilteredDups)
	fmt.Print("After Removing urls with invalid keywords", len(FilteredByKeywords))

	//groupby domain( 1 product per site)

	FilteredByDomains := services.GroupByDomain(FilteredByKeywords)
	fmt.Print("After only keeping one link per site", len(FilteredByDomains))

	//scrape and get all the product details for each link

	var extractedProducts []models.SimilarProduct

	for _, l := range FilteredByDomains {
		u, err := url.Parse(l.Link)
		if err != nil {
			continue
		}

		domain := u.Host

		product, err := services.ScrapeProductObject(r.Context(), l.Link, domain)
		if err != nil {
			continue
		}

		extractedProducts = append(
			extractedProducts,
			models.NewSimilarProduct(product, l.Link, domain),
		)
	}
	fmt.Print("Extracted Product objects", len(extractedProducts))

	//get similaritty
	a := product.Name
	for i := range extractedProducts {
		sim := services.ComputeSimilarityTextOnly(a, extractedProducts[i].Name)
		extractedProducts[i].Similarity = &sim
	}

	if err != nil {
		http.Error(w, "Error while parsing google search results", http.StatusBadRequest)
		return
	}

	res, _ := json.Marshal(extractedProducts)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)

}
