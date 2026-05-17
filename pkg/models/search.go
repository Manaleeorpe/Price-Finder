package models

type ProductMatch struct {
	Name        string `json:"name"`
	Price       string `json:"price"`
	Marketplace string `json:"marketplace"`
	URL         string `json:"url"`
}

type SearchResponse struct {
	Products      []ProductMatch `json:"products"`
	Degraded      bool           `json:"degraded"`
	FailedSources []string       `json:"failed_sources,omitempty"`
}
