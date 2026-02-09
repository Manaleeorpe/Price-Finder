package services

import (
	"price_finder/pkg/config"
	"price_finder/pkg/models"
	"price_finder/pkg/utils"
	"strings"
	"unicode"
)

func CreateProductService(product *models.Product) (*models.Product, error) {
	if err := config.DB.Create(product).Error; err != nil {
		return nil, err
	}

	return product, nil

}

func GetProductByName(productName string) (*models.Product, error) {
	var product models.Product

	err := config.DB.
		Where("name = ?", productName).
		First(&product).Error

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func ValidProduct(product *models.Product) bool {
	if product == nil || product.Name == "" {
		return false
	}

	name := strings.TrimSpace(strings.ToLower(product.Name))

	blacklist := []string{
		"add to your order",
		"frequently bought together",
		"sponsored",
		"buy it with",
		"customers also bought",
		"similar items",
		"recommended",
	}

	if strings.Contains(name, "keyboard shortcut") ||
		strings.Contains(name, "product summary") ||
		len(product.Name) > 120 || len(product.Name) < 5 {
		return false
	}

	for _, bad := range blacklist {
		if name == bad {
			return false
		}
	}

	if len(name) < 8 {
		return false
	}

	hasLetter := false
	for _, r := range name {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}

	if !hasLetter {
		return false
	}

	price, err := utils.ParsePriceToFloat(product.Price)
	if err != nil || price <= 0 {
		return false
	}

	return true
}
