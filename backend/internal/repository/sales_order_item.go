package repository

import (
	"iquartz/internal/model"

	"gorm.io/gorm"
)

type SalesOrderItemRepositoryInterface interface {
	BaseActionInterface[model.SalesOrderItem]
}

type SalesOrderItemRepository struct {
	BaseAction[model.SalesOrderItem]
}

func NewSalesOrderItemRepository(db *gorm.DB) SalesOrderItemRepositoryInterface {
	return &SalesOrderItemRepository{
		BaseAction[model.SalesOrderItem]{db: db},
	}
}
