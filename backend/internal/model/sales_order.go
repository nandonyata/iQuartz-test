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
	Customer    string     `gorm:"type:text;not null" json:"customer"`
	Status      string     `gorm:"type:text;not null;default:'CREATED';check:chk_sales_orders_status,status IN ('CREATED','CANCELLED')" json:"status"`
	Total       int        `gorm:"not null" json:"total"`
	CancelledAt *time.Time `gorm:"type:timestamptz" json:"cancelled_at"`

	Items []SalesOrderItem `gorm:"foreignKey:OrderID" json:"items"`
}

func (SalesOrder) TableName() string {
	return "sales_orders"
}

type SalesOrderInput struct {
	Customer string                `json:"customer" binding:"required"`
	Items    []SalesOrderItemInput `json:"items" binding:"required"`
}
