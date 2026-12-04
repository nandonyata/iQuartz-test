package repository

import (
	"context"
	"iquartz/internal/model"

	"gorm.io/gorm"
)

type BaseActionInterface[T any] interface {
	CreateBulk(ctx context.Context, data []T) error
	Save(ctx context.Context, data *T) error
	FetchByID(ctx context.Context, ID uint) (data *T, err error)
	FetchList(ctx context.Context, filters ...BaseFilter) (data []T, err error)
	Count(ctx context.Context, filter ...BaseFilter) (total int64, err error)
	Delete(ctx context.Context, data *T) error
	HardDelete(ctx context.Context, data *T) error

	WithIDs(ids ...uint) BaseFilter
	WithPagination(data model.PaginationRequest) func(db *gorm.DB) *gorm.DB
}

type BaseFilter = func(*gorm.DB) *gorm.DB

type BaseAction[T any] struct {
	db *gorm.DB
}

// filters

func (a BaseAction[T]) WithIDs(ids ...uint) BaseFilter {
	return func(q *gorm.DB) *gorm.DB {
		return q.Where("id IN (?)", ids)
	}
}

func (a BaseAction[T]) WithPagination(data model.PaginationRequest) func(db *gorm.DB) *gorm.DB {
	return func(query *gorm.DB) *gorm.DB {
		return query.Offset(data.GetOffset()).Limit(data.GetLimit())
	}
}

// Actions

func (a BaseAction[T]) CreateBulk(ctx context.Context, data []T) error {
	return a.db.WithContext(ctx).Create(&data).Error
}

func (a BaseAction[T]) Save(ctx context.Context, data *T) error {
	return a.db.WithContext(ctx).Save(&data).Error
}

func (a BaseAction[T]) FetchByID(ctx context.Context, ID uint) (data *T, err error) {
	return data, a.db.WithContext(ctx).First(&data, "id = ?", ID).Error
}

func (a BaseAction[T]) FetchList(ctx context.Context, filters ...BaseFilter) (data []T, err error) {
	return data, a.db.WithContext(ctx).Scopes(filters...).Order("id DESC").Find(&data).Error
}

func (a BaseAction[T]) Count(ctx context.Context, filters ...BaseFilter) (totalData int64, err error) {
	return totalData, a.db.WithContext(ctx).Model(new(T)).Scopes(filters...).Count(&totalData).Error
}

func (a BaseAction[T]) Delete(ctx context.Context, data *T) error {
	return a.db.WithContext(ctx).Delete(&data).Error
}

func (a BaseAction[T]) HardDelete(ctx context.Context, data *T) error {
	return a.db.WithContext(ctx).Unscoped().Delete(&data).Error
}
