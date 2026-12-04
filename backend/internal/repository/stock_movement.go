package repository

import (
	"iquartz/internal/model"

	"gorm.io/gorm"
)

type StockMovementRepositoryInterface interface {
	BaseActionInterface[model.StockMovement]
	WithProductID(productID int) BaseFilter
}

type StockMovementRepository struct {
	BaseAction[model.StockMovement]
}

func NewStockMovementRepository(db *gorm.DB) StockMovementRepositoryInterface {
	return &StockMovementRepository{
		BaseAction[model.StockMovement]{db: db},
	}
}

func (a *StockMovementRepository) WithProductID(productID int) BaseFilter {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("product_id = ?", productID)
	}
}
