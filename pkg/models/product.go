package models

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name      string `gorm:"" json:"Name"`
	Category  string `gorm:"" json:"Category"`
	Price     string `gorm:"" json:"Price"`
	UpdatedAt *time.Time
}

type SimilarProduct struct {
	Name           string `gorm:"" json:"Name"`
	Price          string `gorm:"" json:"Price"`
	Link           string `gorm:"" json:"Link"`
	Marketplace    string `gorm:"" json:"Marketplace"`
	TextEmbedding  []float64
	ImageEmbedding []float64
	Similarity     *SimilarityResult
}

type SimilarityResult struct {
	CandidateIndex int
	Score          float64
	Breakdown      SimilarityBreakdown
}

type SimilarityBreakdown struct {
	TextSimilarity      float64 `json:"text_similarity"`
	AttributeSimilarity float64 `json:"attribute_similarity"`
	ImageSimilarity     float64 `json:"image_similarity"`
	FinalScore          float64 `json:"final_score"`
}

func NewSimilarProduct(p *Product, link, marketplace string) SimilarProduct {
	return SimilarProduct{
		Name:        p.Name,
		Price:       p.Price,
		Link:        link,
		Marketplace: marketplace,
	}
}
