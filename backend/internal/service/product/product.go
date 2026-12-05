package product

import (
	"context"
	"errors"
	"iquartz/internal/model"
	"iquartz/internal/repository"
	"iquartz/util.go"
	"time"

	"github.com/sirupsen/logrus"
)

type ProductServiceInterface interface {
	FetchList(ctx context.Context, query model.ProductQuery) (*model.PaginationResponse[model.ProductDTO], error)
	Create(ctx context.Context, in model.ProductInput) error
	Update(ctx context.Context, id uint, in model.ProductUpdateInput) error
	Delete(ctx context.Context, id uint) error
}

type ProductService struct {
	logger                  *logrus.Logger
	productRepository       repository.ProductRepositoryInterface
	stockMovementRepository repository.StockMovementRepositoryInterface
}

func NewProductService(
	logger *logrus.Logger,
	productRepository repository.ProductRepositoryInterface,
	stockMovementRepository repository.StockMovementRepositoryInterface,
) ProductServiceInterface {
	return &ProductService{
		logger:                  logger,
		productRepository:       productRepository,
		stockMovementRepository: stockMovementRepository,
	}
}

func (s *ProductService) FetchList(ctx context.Context, query model.ProductQuery) (*model.PaginationResponse[model.ProductDTO], error) {
	filters := []repository.BaseFilter{
		s.productRepository.WithPreloadLatestStockMovement(),
	}

	if !util.IsEmptyString(query.Search) {
		filters = append(filters, s.productRepository.WithSearch(query.Search))
	}

	if query.IsPaginationApplicable() {
		totalData, err := s.productRepository.Count(ctx, filters...)
		if err != nil {
			s.logger.Error(ctx, "FetchList: Failed to count total data", map[string]any{
				"error": err,
			})
			return nil, err
		}
		query.TotalData = totalData

		filters = append(filters, s.productRepository.WithPagination(query.PaginationRequest))
	}

	products, err := s.productRepository.FetchList(ctx, filters...)
	if err != nil {
		s.logger.Error(ctx, "FetchList: Failed to fetch products", map[string]any{
			"error": err,
		})
		return nil, err
	}

	out := make([]model.ProductDTO, 0, len(products))
	for _, p := range products {
		out = append(out, s.toDTO(ctx, p))
	}

	return &model.PaginationResponse[model.ProductDTO]{
		Data:      out,
		TotalPage: query.GetTotalPage(),
		TotalData: query.GetTotalData(),
		NextPage:  query.HasNextPage(),
	}, nil
}

func (s *ProductService) toDTO(ctx context.Context, product model.Product) model.ProductDTO {
	var movement *time.Time
	if product.StockMovements != nil && len(product.StockMovements) > 0 {
		movement = &product.StockMovements[0].CreatedAt
	}
	return model.ProductDTO{
		Product:        product,
		LastMovementAt: movement,
	}
}

func (s *ProductService) Create(ctx context.Context, in model.ProductInput) error {
	// validation
	if util.IsEmptyString(in.Name) {
		return errors.New("name is required")
	}
	if util.IsEmptyString(in.SKU) {
		return errors.New("sku is required")
	}
	if in.Price <= 0 {
		return errors.New("price is required and negative value is not allowed")
	}
	if in.Stock < 0 {
		return errors.New("stock cannot be negative")
	}

	product := model.Product{
		SKU:      in.SKU,
		Name:     in.Name,
		Stock:    in.Stock,
		Price:    in.Price,
		IsActive: true,
	}
	if err := s.productRepository.Save(ctx, &product); err != nil {
		s.logger.Error(ctx, "Create: Failed to save product", map[string]any{
			"error": err,
		})
		return errors.New("error saving product")
	}

	return nil
}

func (s *ProductService) Update(ctx context.Context, id uint, in model.ProductUpdateInput) error {
	if util.IsEmptyString(in.Name) {
		return errors.New("name is required")
	}
	if in.Price <= 0 {
		return errors.New("price is required")
	}

	// find
	product, err := s.productRepository.FetchByID(ctx, id)
	if err != nil {
		s.logger.Error(ctx, "Update: Failed to find product", map[string]any{
			"id":    id,
			"error": err,
		})
		return errors.New("product not found")
	}

	// update
	product.Name = in.Name
	product.Price = in.Price
	if err := s.productRepository.Save(ctx, product); err != nil {
		s.logger.Error(ctx, "Update: Failed to save product", map[string]any{
			"error": err,
		})
		return errors.New("error saving product")
	}

	return nil
}

func (s *ProductService) Delete(ctx context.Context, id uint) error {
	// find
	product, err := s.productRepository.FetchByID(ctx, id)
	if err != nil {
		s.logger.Error(ctx, "Delete: Failed to find product", map[string]any{
			"id":    id,
			"error": err,
		})
		return errors.New("product not found")
	}

	// check movements
	stockMovementCount, err := s.stockMovementRepository.Count(
		ctx, s.stockMovementRepository.WithProductID(product.ID),
	)
	if err != nil {
		s.logger.Error(ctx, "Delete: Failed to count stock movement", map[string]any{
			"id":    id,
			"error": err,
		})
		return errors.New("failed to count history")
	}

	if stockMovementCount > 0 {
		return errors.New("product has history")
	}

	// delete
	if err := s.productRepository.Delete(ctx, product); err != nil {
		s.logger.Error(ctx, "Delete: Failed to count stock movement", map[string]any{
			"id":    id,
			"error": err,
		})
		return errors.New("failed to delete product")
	}

	return nil
}
