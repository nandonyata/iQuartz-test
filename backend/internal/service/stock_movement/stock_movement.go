package stock_movement

import (
	"context"
	"errors"
	"iquartz/internal/model"
	"iquartz/internal/repository"

	"github.com/sirupsen/logrus"
)

type StockMovementServiceInterface interface {
	UpdateStock(ctx context.Context, productID uint, in model.StockMovementInput) error
	FetchHistoryList(ctx context.Context, productID uint) ([]model.StockMovement, error)
}

type StockMovementService struct {
	logger                  *logrus.Logger
	productRepository       repository.ProductRepositoryInterface
	stockMovementRepository repository.StockMovementRepositoryInterface
}

func NewStockMovementService(
	logger *logrus.Logger,
	productRepository repository.ProductRepositoryInterface,
	stockMovementRepository repository.StockMovementRepositoryInterface,
) StockMovementServiceInterface {
	return &StockMovementService{
		logger:                  logger,
		productRepository:       productRepository,
		stockMovementRepository: stockMovementRepository,
	}
}

func (s *StockMovementService) UpdateStock(ctx context.Context, productID uint, in model.StockMovementInput) error {
	// find
	product, err := s.productRepository.FetchByID(ctx, productID)
	if err != nil {
		s.logger.Error(ctx, "UpdateStock: Failed to find product", map[string]any{
			"id":    productID,
			"error": err,
		})
		return errors.New("product not found")
	}
	product.Stock -= in.Qty

	// validations
	if in.Qty < 0 {
		return errors.New("invalid quantity")
	}
	if in.Type != "in" && in.Type != "out" {
		return errors.New("invalid type")
	}
	if product.Stock < 0 {
		return errors.New("insufficient")
	}

	// update stock
	stockMovement := model.StockMovement{
		Type:      in.Type,
		Qty:       in.Qty,
		Note:      in.Note,
		ProductID: productID,
	}

	if err := s.stockMovementRepository.UpdateStockWithProduct(ctx, product, &stockMovement); err != nil {
		s.logger.Error(ctx, "UpdateStock: Failed to update stock movement", map[string]any{
			"product_id": product,
			"error":      err,
		})
		return errors.New("failed to update stock")
	}

	return nil
}

func (s *StockMovementService) FetchHistoryList(ctx context.Context, productID uint) ([]model.StockMovement, error) {
	stockMovements, err := s.stockMovementRepository.FetchList(ctx, s.stockMovementRepository.WithProductID(productID))
	if err != nil {
		s.logger.Error(ctx, "FetchHistoryList: Failed to fetch stock movement", map[string]any{
			"product_id": productID,
			"error":      err,
		})
		return nil, errors.New("failed to fetch history")
	}

	return stockMovements, nil
}
