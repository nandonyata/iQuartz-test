package model

import "gorm.io/gorm"

type SalesOrderItem struct {
	gorm.Model
	SKU       string `gorm:"type:text;not null;index" json:"sku"`
	Qty       int    `gorm:"not null;check:chk_sales_order_items_qty,qty > 0" json:"qty"`
	UnitPrice int    `gorm:"not null" json:"unit_price"`

	OrderID int        `gorm:"not null;index" json:"order_id"`
	Order   SalesOrder `gorm:"foreignKey:OrderID;references:ID" json:"order"`
	Product Product    `gorm:"foreignKey:SKU;references:SKU" json:"product"`
}

func (SalesOrderItem) TableName() string {
	return "sales_order_items"
}

type SalesOrderItemInput struct {
	SKU string `json:"sku" binding:"required"`
	Qty int    `json:"qty" binding:"required"`
}
