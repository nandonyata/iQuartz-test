package model

import "gorm.io/gorm"

type StockMovement struct {
	gorm.Model
	Type string  `gorm:"type:text;not null;check:chk_stock_movements_type,type IN ('in','out')"`
	Qty  int     `gorm:"not null;check:chk_stock_movements_qty,qty > 0"`
	Note *string `gorm:"type:text"`

	ProductID int      `gorm:"not null;index" json:"product_id"`
	Product   *Product `gorm:"foreignKey:ProductID;references:ID;OnDelete:CASCADE;"`
}

func (*StockMovement) TableName() string {
	return "stock_movements"
}
