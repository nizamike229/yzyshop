package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name        string `gorm:"unique"`
	Description string
	Price       float64
}

type ProductRequest struct {
	Name        string
	Description string
	Price       float64
}
