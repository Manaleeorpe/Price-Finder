package services

import (
	"price_finder/pkg/config"
	"price_finder/pkg/models"
)

func GetDOMSelectors(Marketplace, SelectorType string) ([]models.Dom_selectors, error) {
	var selectors []models.Dom_selectors

	dbResult := config.DB.Where("marketplace = ? AND selector_type = ? AND is_active = ?", Marketplace, SelectorType, true).Order("priority ASC").Find(&selectors)

	if dbResult.Error != nil {
		return nil, dbResult.Error
	}

	return selectors, nil
}
