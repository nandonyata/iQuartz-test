package stock_movement

import (
	"context"
	"errors"
	"iquartz/internal/model"
	"iquartz/internal/repository"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockMovementServiceInterface interface {
	UpdateStock(ctx context.Context, productID uint, in model.StockMovementInput) error
	FetchHistoryList(ctx context.Context, productID uint) ([]model.StockMovement, error)
}

type StockMovementService struct {
	logger                  *logrus.Logger
	stockMovementRepository repository.StockMovementRepositoryInterface
}

type InsufficientStockError struct {
	Available int
}

func (e *InsufficientStockError) Error() string {
	return "insufficient stock"
}

func NewStockMovementService(
	logger *logrus.Logger,
	stockMovementRepository repository.StockMovementRepositoryInterface,
) StockMovementServiceInterface {
	return &StockMovementService{
		logger:                  logger,
		stockMovementRepository: stockMovementRepository,
	}
}

func (s *StockMovementService) UpdateStock(ctx context.Context, productID uint, in model.StockMovementInput) error {
	if in.Qty <= 0 {
		return errors.New("invalid quantity")
	}
	if in.Type != "in" && in.Type != "out" {
		return errors.New("invalid type")
	}
	stockMovement := model.StockMovement{
		Type:      in.Type,
		Qty:       in.Qty,
		Note:      in.Note,
		ProductID: productID,
	}

	if err := s.stockMovementRepository.UpdateStockWithProduct(ctx, productID, &stockMovement); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		var insufficientStock *repository.InsufficientStockError
		if errors.As(err, &insufficientStock) {
			return &InsufficientStockError{Available: insufficientStock.Available}
		}

		s.logger.Error(ctx, "UpdateStock: Failed to update stock movement", map[string]any{
			"product_id": productID,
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
