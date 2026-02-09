package services

import (
	"price_finder/pkg/config"
	"price_finder/pkg/models"
)

func AddNewProductPrice(Price *models.Prices) (*models.Prices, error) {

	err := config.DB.Create(Price).Error

	if err != nil {
		return nil, err
	}

	return Price, nil
}
