package product

import (
	"context"
	"iquartz/internal/model"
	"iquartz/internal/repository"
	"iquartz/util.go"
	"time"

	"github.com/sirupsen/logrus"
)

type ProductServiceInterface interface {
	FetchList(ctx context.Context, query model.ProductQuery) (*model.PaginationResponse[model.ProductDTO], error)
}

type ProductService struct {
	logger            *logrus.Logger
	productRepository repository.ProductRepositoryInterface
}

func NewProductService(
	logger *logrus.Logger,
	productRepository repository.ProductRepositoryInterface,
) ProductServiceInterface {
	return &ProductService{
		logger:            logger,
		productRepository: productRepository,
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
	if product.StockMovements != nil {
		movement = &product.StockMovements[0].CreatedAt
	}
	return model.ProductDTO{
		Product:        product,
		LastMovementAt: movement,
	}
}
