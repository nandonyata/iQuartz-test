package repository

import (
	"context"
	"iquartz/internal/model"

	"gorm.io/gorm"
)

type SalesOrderRepositoryInterface interface {
	BaseActionInterface[model.SalesOrder]

	Transaction(
		ctx context.Context,
		fn func(
			salesOrderRepository SalesOrderRepositoryInterface,
			productRepository ProductRepositoryInterface,
			stockMovementRepository StockMovementRepositoryInterface,
			salesOrderItemRepository SalesOrderItemRepositoryInterface,
		) error,
	) error
}

type SalesOrderRepository struct {
	BaseAction[model.SalesOrder]
}

func NewSalesOrderRepository(db *gorm.DB) SalesOrderRepositoryInterface {
	return &SalesOrderRepository{
		BaseAction[model.SalesOrder]{db: db},
	}
}

func (a *SalesOrderRepository) Transaction(
	ctx context.Context,
	fn func(
		salesOrderRepository SalesOrderRepositoryInterface,
		productRepository ProductRepositoryInterface,
		stockMovementRepository StockMovementRepositoryInterface,
		salesOrderItemRepository SalesOrderItemRepositoryInterface,
	) error,
) error {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		salesOrderRepo := &SalesOrderRepository{
			BaseAction: BaseAction[model.SalesOrder]{
				db: tx,
			},
		}
		productRepo := &ProductRepository{
			BaseAction: BaseAction[model.Product]{
				db: tx,
			},
		}
		stockMovementRepo := &StockMovementRepository{
			BaseAction: BaseAction[model.StockMovement]{
				db: tx,
			},
		}
		salesOrderItemRepo := &SalesOrderItemRepository{
			BaseAction: BaseAction[model.SalesOrderItem]{
				db: tx,
			},
		}

		return fn(salesOrderRepo, productRepo, stockMovementRepo, salesOrderItemRepo)
	})
}
