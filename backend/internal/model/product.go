package model

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	SKU      string `gorm:"type:text;unique;not null" json:"sku"`
	Name     string `gorm:"type:text;not null" json:"name"`
	Price    int    `gorm:"type:integer;not null;check:price >= 0" json:"price"`
	Stock    int    `gorm:"type:integer;not null;check:stock >= 0" json:"stock"`
	IsActive bool   `gorm:"deafult:true;not null" json:"is_active"`

	StockMovements []StockMovement `json:"stock_movements"`
}

type ProductDTO struct {
	Product
	LastMovementAt *time.Time `json:"last_movement_at"`
}

type ProductQuery struct {
	Search string `form:"search", json:"search"`
	PaginationRequest
}

type ProductInput struct {
	SKU   string `json:"sku" binding:"required"`
	Name  string `json:"name" binding:"required"`
	Price int    `json:"price" binding:"required"`
	Stock int    `json:"stock" binding:"required"`
}

type ProductUpdateInput struct {
	Name  string `json:"name" binding:"required"`
	Price int    `json:"price" binding:"required"`
}
