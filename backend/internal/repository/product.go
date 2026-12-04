package repository

import (
	"iquartz/internal/model"

	"gorm.io/gorm"
)

type ProductRepositoryInterface interface {
	BaseActionInterface[model.Product]
	WithSearch(search string) BaseFilter
}

type ProductRepository struct {
	BaseAction[model.Product]
}

func NewProductRepository(db *gorm.DB) ProductRepositoryInterface {
	return &ProductRepository{
		BaseAction[model.Product]{db: db},
	}
}

func (a *ProductRepository) WithSearch(search string) BaseFilter {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("name ILIKE ? OR sku ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
}
