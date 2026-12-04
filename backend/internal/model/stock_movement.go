package model

import "gorm.io/gorm"

type StockMovement struct {
	gorm.Model
	Type string  `gorm:"type:text;not null;check:chk_stock_movements_type,type IN ('in','out')" json:"type"`
	Qty  int     `gorm:"not null;check:chk_stock_movements_qty,qty > 0" json:"qty"`
	Note *string `gorm:"type:text" json:"note"`

	ProductID uint     `gorm:"not null;index" json:"product_id"`
	Product   *Product `gorm:"foreignKey:ProductID;references:ID;OnDelete:CASCADE;" json:"product"`
	OrderID   *uint    `json:"-"`
}

func (*StockMovement) TableName() string {
	return "stock_movements"
}

type StockMovementInput struct {
	Type string  `json:"type" binding:"required"`
	Note *string `json:"note"`
	Qty  int     `json:"qty" binding:"required"`
}
