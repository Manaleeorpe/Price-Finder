package models

import "gorm.io/gorm"

type Dom_selectors struct {
	gorm.Model
	Marketplace  string
	SelectorType string
	SelectorText string
	Priority     int
	Is_Active    bool
}
