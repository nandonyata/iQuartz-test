package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	OrderCreated   = "CREATED"
	OrderCancelled = "CANCELLED"
)

type SalesOrder struct {
	gorm.Model
	Customer    string     `gorm:"type:text;not null"`
	Status      string     `gorm:"type:text;not null;default:'CREATED';check:chk_sales_orders_status,status IN ('CREATED','CANCELLED')"`
	Total       int        `gorm:"not null"`
	CancelledAt *time.Time `gorm:"type:timestamptz"`

	Items []SalesOrderItem `gorm:"foreignKey:OrderID"`
}

func (SalesOrder) TableName() string {
	return "sales_orders"
}

type SalesOrderItem struct {
	gorm.Model
	SKU       string `gorm:"type:text;not null;index"`
	Qty       int    `gorm:"not null;check:chk_sales_order_items_qty,qty > 0"`
	UnitPrice int    `gorm:"not null"`

	OrderID int        `gorm:"not null;index"`
	Order   SalesOrder `gorm:"foreignKey:OrderID;references:ID"`
	Product Product    `gorm:"foreignKey:SKU;references:SKU"`
}

func (SalesOrderItem) TableName() string {
	return "sales_order_items"
}
