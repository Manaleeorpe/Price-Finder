package models

import "gorm.io/gorm"

type Prices struct {
	gorm.Model
	ProductUrlID uint
	ProductUrl   Product_url `gorm:"foreignKey:ProductUrlID;constraint:OnDelete:CASCADE;"`
	Price        float64
	PriceString  string
	Currency     string
}
