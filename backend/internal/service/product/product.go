package product

import (
	"context"
	"iquartz/internal/model"
	"iquartz/internal/repository"
	"iquartz/util.go"

	"github.com/sirupsen/logrus"
)

type ProductServiceInterface interface {
	FetchList(ctx context.Context, query model.ProductQuery) (*model.PaginationResponse[model.Product], error)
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

func (s *ProductService) FetchList(ctx context.Context, query model.ProductQuery) (*model.PaginationResponse[model.Product], error) {
	filters := []repository.BaseFilter{}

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

	return &model.PaginationResponse[model.Product]{
		Data:      products,
		TotalPage: query.GetTotalPage(),
		TotalData: query.GetTotalData(),
		NextPage:  query.HasNextPage(),
	}, nil
}
