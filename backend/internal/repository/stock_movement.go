package repository

import (
	"context"
	"iquartz/internal/model"

	"gorm.io/gorm"
)

type StockMovementRepositoryInterface interface {
	BaseActionInterface[model.StockMovement]
	UpdateStockWithProduct(ctx context.Context, product *model.Product, stockMovement *model.StockMovement) error

	WithProductID(productID uint) BaseFilter
	WithOrderID(orderID uint) BaseFilter
	WithPreloadProduct() BaseFilter
}

type StockMovementRepository struct {
	BaseAction[model.StockMovement]
}

func NewStockMovementRepository(db *gorm.DB) StockMovementRepositoryInterface {
	return &StockMovementRepository{
		BaseAction[model.StockMovement]{db: db},
	}
}

func (a *StockMovementRepository) UpdateStockWithProduct(ctx context.Context, product *model.Product, stockMovement *model.StockMovement) error {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(product).Error; err != nil {
			return err
		}

		if err := tx.Create(stockMovement).Error; err != nil {
			return err
		}

		return nil
	})
}

func (a *StockMovementRepository) WithProductID(productID uint) BaseFilter {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("product_id = ?", productID)
	}
}

func (a *StockMovementRepository) WithOrderID(orderID uint) BaseFilter {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("order_id = ?", orderID)
	}
}

func (a *StockMovementRepository) WithPreloadProduct() BaseFilter {
	return func(q *gorm.DB) *gorm.DB {
		return q.Preload("Product")
	}
}
