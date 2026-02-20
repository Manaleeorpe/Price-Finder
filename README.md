# Price Finder (Backend)

A Go-based backend service that extracts product details from e-commerce product pages, stores price snapshots, and finds similar products across other marketplaces.

This project is designed to solve a practical problem recruiters can evaluate quickly: **given one product URL, can we automatically fetch price data and compare alternatives from other sites?**

## What this project does

- Accepts a product URL and extracts product name + price.
- Uses a multi-step extraction pipeline for reliability:
  1. JSON-LD parsing
  2. DOM selector parsing
  3. Crawl4AI HTML extraction fallback
  4. Crawl4AI + LLM structured extraction fallback
- Persists products, product URLs, and price records in PostgreSQL via GORM.
- Finds similar products by:
  - Normalizing product name
  - Querying Google SERP results (SerpAPI)
  - Filtering/cleaning candidate URLs
  - Scraping candidates and scoring text similarity

## Tech stack

- **Language:** Go
- **HTTP Routing:** Gorilla Mux
- **DB ORM:** GORM
- **Database:** PostgreSQL
- **HTML Parsing:** goquery
- **CORS:** rs/cors
- **External APIs:** SerpAPI, Crawl4AI (and Crawl4AI LLM endpoint)

## API endpoints

### 1) Save/check product URL + latest extracted price

`POST /productUrl`

Example request body:

```json
{
  "Url": "https://www.amazon.in/example-product-url"
}
```

Behavior:
- Derives marketplace from hostname.
- Scrapes product details.
- Creates product if not already present.
- Creates product URL record if not already present.
- Stores a new price row.

---

### 2) Find similar products for a saved product URL

`GET /Compare/{ID}`

Example:

```bash
GET /Compare/1
```

Behavior:
- Loads base product by product URL ID.
- Searches web results in multiple pages.
- Removes duplicate links and non-product pages.
- Keeps one candidate per domain.
- Scrapes candidate product pages.
- Returns candidates with similarity score breakdown.

## Local setup

### Prerequisites

- Go 1.24+
- PostgreSQL
- Valid API/service endpoints for SerpAPI + Crawl4AI

### 1) Clone and install dependencies

```bash
git clone <your-repo-url>
cd Price-Finder
go mod download
```

### 2) Configure environment variables

Create `.env` in project root:

```env
DATABASE_URL=postgres://user:password@localhost:5432/price_finder?sslmode=disable
PORT=8080
SERPAPI_KEY=your_serpapi_key
Crawl4AIUrl=http://localhost:11235/crawl
Crawl4AILLMUrl=http://localhost:8000/llm/
OpenSerpUrl=https://example-opensearch-endpoint
```

### 3) Run the server

```bash
go run ./cmd/main
```

The server starts on:

- `http://0.0.0.0:8080` (or `PORT` from env)

## Data model (high level)

- `Product`
  - Core product entity (`Name`, `Price`, etc.)
- `Product_url`
  - Product page URL + marketplace + `ProductID`
- `Prices`
  - Historical price snapshot rows per `ProductUrlID`
- `Dom_selectors`
  - Marketplace-specific selectors used in DOM extraction

## Project structure

```text
cmd/main/                     # app entrypoint
pkg/config/                   # DB setup
pkg/controllers/              # HTTP handlers
pkg/routes/                   # API route registration
pkg/models/                   # GORM models + API data structures
pkg/services/                 # scraping/search/filter/similarity services
pkg/utils/                    # parsing helpers
```

## Recruiter notes

This repository demonstrates:

- Building a real backend service in Go with clean package separation.
- Working with unreliable external web data using layered fallbacks.
- Combining scraping + API integration + persistence in one workflow.
- Practical handling of deduplication, URL quality filtering, and fuzzy product matching.

Potential next improvements:

- Add test coverage for extractor and similarity logic.
- Add authentication/rate-limits for public API usage.
- Add observability (structured logs + metrics).
- Add Swagger/OpenAPI docs.

## Recruiter Quick Demo

Use these commands to test the main flow quickly after starting the server.

### 1) Add a product URL and store extracted price

```bash
curl -X POST "http://localhost:8080/productUrl" \
  -H "Content-Type: application/json" \
  -d '{
    "Url": "https://www.amazon.in/example-product-url"
  }'
```

Sample response (`200 OK`):

```json
{
  "ID": 1,
  "CreatedAt": "2026-02-20T12:34:56Z",
  "UpdatedAt": "2026-02-20T12:34:56Z",
  "DeletedAt": null,
  "ProductID": 7,
  "Product": {
    "ID": 7,
    "Name": "Apple Watch SE (2nd Gen)",
    "Price": "29999"
  },
  "Marketplace": "amazon.in",
  "Url": "https://www.amazon.in/example-product-url",
  "MarketplaceProductID": ""
}
```

### 2) Compare with similar products

```bash
curl "http://localhost:8080/Compare/1"
```

Sample response (`200 OK`):

```json
[
  {
    "Name": "Apple Watch SE GPS 44mm",
    "Price": "28999",
    "Link": "https://www.flipkart.com/example-product",
    "Marketplace": "www.flipkart.com",
    "Similarity": {
      "CandidateIndex": 0,
      "Score": 0.78,
      "Breakdown": {
        "text_similarity": 0.78,
        "attribute_similarity": 0,
        "image_similarity": 0,
        "final_score": 0.78
      }
    }
  }
]
```

### Notes for reviewers

- Response fields may vary slightly depending on site markup and external API availability.
- The first endpoint must run successfully before using `GET /Compare/{ID}` because comparison requires a saved `Product_url` ID.
