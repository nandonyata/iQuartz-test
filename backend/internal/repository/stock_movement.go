package repository

import (
	"context"
	"errors"
	"iquartz/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrInsufficientStock = errors.New("insufficient stock")

type InsufficientStockError struct {
	Available int
}

func (e *InsufficientStockError) Error() string {
	return ErrInsufficientStock.Error()
}

type StockMovementRepositoryInterface interface {
	BaseActionInterface[model.StockMovement]
	UpdateStockWithProduct(ctx context.Context, productID uint, stockMovement *model.StockMovement) error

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

func (a *StockMovementRepository) UpdateStockWithProduct(ctx context.Context, productID uint, stockMovement *model.StockMovement) error {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product model.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, "id = ?", productID).Error; err != nil {
			return err
		}

		if stockMovement.Type == "in" {
			product.Stock += stockMovement.Qty
		} else {
			if product.Stock < stockMovement.Qty {
				return &InsufficientStockError{Available: product.Stock}
			}
			product.Stock -= stockMovement.Qty
		}

		if err := tx.Model(&product).Update("stock", product.Stock).Error; err != nil {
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
