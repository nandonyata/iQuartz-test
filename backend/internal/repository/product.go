package repository

import (
	"context"
	"iquartz/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProductRepositoryInterface interface {
	BaseActionInterface[model.Product]
	BulkUpdateStock(ctx context.Context, products []model.Product) error
	LockFetchList(ctx context.Context, filters ...BaseFilter) ([]model.Product, error)

	WithSearch(search string) BaseFilter
	WithPreloadLatestStockMovement() BaseFilter
	WithSKUs(SKUs []string) BaseFilter
	WithIsActive(isActive bool) BaseFilter
}

type ProductRepository struct {
	BaseAction[model.Product]
}

func NewProductRepository(db *gorm.DB) ProductRepositoryInterface {
	return &ProductRepository{
		BaseAction[model.Product]{db: db},
	}
}

func (a *ProductRepository) BulkUpdateStock(ctx context.Context, products []model.Product) error {
	return a.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"stock"}),
	}).Create(&products).Error
}

func (a *ProductRepository) LockFetchList(ctx context.Context, filters ...BaseFilter) ([]model.Product, error) {
	var products []model.Product

	err := a.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Scopes(filters...).
		Find(&products).Error

	return products, err
}

func (a *ProductRepository) WithSearch(search string) BaseFilter {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("name ILIKE ? OR sku ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
}

func (a *ProductRepository) WithPreloadLatestStockMovement() BaseFilter {
	return func(q *gorm.DB) *gorm.DB {
		return q.Preload("StockMovements",
			"id IN (SELECT MAX(id) FROM stock_movements GROUP BY product_id)")
	}
}

func (a *ProductRepository) WithSKUs(SKUs []string) BaseFilter {
	query := a.db.Model(&model.Product{}).Select("id").Where("sku in (?)", SKUs)
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("id in (?)", query)
	}
}

func (a *ProductRepository) WithIsActive(isActive bool) BaseFilter {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("is_active = ?", isActive)
	}
}
