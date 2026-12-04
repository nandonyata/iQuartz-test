package model

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	SKU      string `gorm:"type:text;unique;not null" json:"sku"`
	Name     string `gorm:"type:text;not null" json:"name"`
	Price    int    `gorm:"type:integer;not null;check:price >= 0" json:"price"`
	IsActive bool   `gorm:"deafult:true;not null" json:"is_active"`
}

type ProductQuery struct {
	Search string `form:"search", json:"search"`
	PaginationRequest
}
