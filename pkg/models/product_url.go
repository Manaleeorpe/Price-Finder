package models

import "gorm.io/gorm"

type Product_url struct {
	gorm.Model

	ProductID            uint
	Product              Product `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE;"`
	Marketplace          string
	Url                  string
	MarketplaceProductID string
}

type CrawlResponse struct {
	Success bool `json:"success"`
	Results []struct {
		URL  string `json:"url"`
		HTML string `json:"html"`
	} `json:"results"`
}
