package orders

import (
	"context"
	"errors"
	"fmt"
	"iquartz/internal/model"
	"iquartz/internal/repository"
	"iquartz/util.go"

	"github.com/sirupsen/logrus"
)

type SalesOrderServiceInterface interface {
	AddOrder(ctx context.Context, in model.SalesOrderInput) (*model.SalesOrder, error)
	CancelOrder(ctx context.Context, salesOrderID uint) error
	FetchOrderDetail(ctx context.Context, salesOrderID uint) (*model.SalesOrder, error)
}

type SalesOrderService struct {
	logger               *logrus.Logger
	salesOrderRepository repository.SalesOrderRepositoryInterface
}

type InsufficientStockError struct {
	SKU       string
	Available int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("insufficient stock for sku %s", e.SKU)
}

func NewSalesOrderService(
	logger *logrus.Logger,
	salesOrderRepository repository.SalesOrderRepositoryInterface,
) SalesOrderServiceInterface {
	return &SalesOrderService{
		logger:               logger,
		salesOrderRepository: salesOrderRepository,
	}
}

// AddOrder runs inside a single transaction query.
// It will lock the product rows, update it and create entities accordingly (stock movements,
// sales order, sales order items)
func (s *SalesOrderService) AddOrder(ctx context.Context, in model.SalesOrderInput) (*model.SalesOrder, error) {
	var salesOrder *model.SalesOrder

	if len(in.Items) == 0 {
		return nil, errors.New("items are required")
	}

	productSKUs := make([]string, 0, len(in.Items))
	qtyContainer := make(map[string]int, len(in.Items))
	for i := 0; i < len(in.Items); i++ {
		sku := in.Items[i].SKU
		qty := in.Items[i].Qty
		if util.IsEmptyString(sku) {
			return nil, errors.New("sku is required")
		}
		if qty <= 0 {
			return nil, fmt.Errorf("qty for sku %s must be greater than zero", sku)
		}
		if _, exists := qtyContainer[sku]; exists {
			return nil, fmt.Errorf("duplicate sku: %s", sku)
		}

		productSKUs = append(productSKUs, sku)
		qtyContainer[sku] = qty
	}

	err := s.salesOrderRepository.Transaction(
		ctx,
		func(
			salesOrderRepository repository.SalesOrderRepositoryInterface,
			productRepository repository.ProductRepositoryInterface,
			stockMovementRepository repository.StockMovementRepositoryInterface,
			salesOrderItemRepository repository.SalesOrderItemRepositoryInterface,
		) error {
			products, err := productRepository.LockFetchList(
				ctx,
				productRepository.WithIsActive(true),
				productRepository.WithSKUs(productSKUs),
			)
			if err != nil {
				s.logger.Error(ctx, "AddOrder: Failed to fetch products", map[string]any{
					"error": err,
				})
				return err
			}

			productsBySKU := make(map[string]model.Product, len(products))
			for i := 0; i < len(products); i++ {
				productsBySKU[products[i].SKU] = products[i]
			}
			for i := 0; i < len(productSKUs); i++ {
				if _, exists := productsBySKU[productSKUs[i]]; !exists {
					return fmt.Errorf("unknown or inactive sku: %s", productSKUs[i])
				}
			}

			// calculate
			totalPrice := int(0)
			stockMovements := make([]model.StockMovement, 0, len(products))
			salesOrderItems := make([]model.SalesOrderItem, 0, len(products))

			for i := 0; i < len(products); i++ {
				sku := products[i].SKU
				price := products[i].Price
				qty, ok := qtyContainer[sku]
				if ok {
					totalPrice += qty * price
				}

				if qty > products[i].Stock {
					return &InsufficientStockError{SKU: sku, Available: products[i].Stock}
				}

				products[i].Stock -= qty

				stockMovements = append(stockMovements, model.StockMovement{
					Type:      "out",
					Qty:       qty,
					Note:      nil,
					ProductID: products[i].ID,
					// OrderID:
				})

				salesOrderItems = append(salesOrderItems, model.SalesOrderItem{
					SKU:       sku,
					Qty:       qty,
					UnitPrice: price,
					// OrderID:
				})
			}

			salesOrder = &model.SalesOrder{
				Customer: in.Customer,
				Status:   "CREATED",
				Total:    totalPrice,
			}
			if err := salesOrderRepository.Save(ctx, salesOrder); err != nil {
				s.logger.Error(ctx, "AddOrder: Failed to create sales order", map[string]any{
					"error": err,
				})
				return err
			}

			for i := 0; i < len(salesOrderItems); i++ {
				salesOrderItems[i].OrderID = salesOrder.ID
			}
			if err := salesOrderItemRepository.CreateBulk(ctx, salesOrderItems); err != nil {
				s.logger.Error(ctx, "AddOrder: Failed to bulk create items", map[string]any{
					"error": err,
				})
				return err
			}
			salesOrder.Items = salesOrderItems

			if err := productRepository.BulkUpdateStock(ctx, products); err != nil {
				s.logger.Error(ctx, "AddOrder: Failed to decrement product stocks", map[string]any{
					"error": err,
				})
				return err
			}

			for i := 0; i < len(stockMovements); i++ {
				stockMovements[i].OrderID = &salesOrder.ID
			}
			if err := stockMovementRepository.CreateBulk(ctx, stockMovements); err != nil {
				s.logger.Error(ctx, "AddOrder: Failed to bulk create stock movements", map[string]any{
					"error": err,
				})
				return err
			}

			return nil
		},
	)

	return salesOrder, err
}

// CancelOrder runs inside a single transaction query.
// It will update the sales order status to be 'CANCELLED',
// lock the product rows and refund it's stocks value
func (s *SalesOrderService) CancelOrder(ctx context.Context, salesOrderID uint) error {
	return s.salesOrderRepository.Transaction(
		ctx,
		func(
			salesOrderRepository repository.SalesOrderRepositoryInterface,
			productRepository repository.ProductRepositoryInterface,
			stockMovementRepository repository.StockMovementRepositoryInterface,
			salesOrderItemRepository repository.SalesOrderItemRepositoryInterface,
		) error {
			salesOrder, err := salesOrderRepository.LockFetchByID(ctx, salesOrderID)
			if err != nil {
				s.logger.Error(ctx, "CancelOrder: Failed to fetch sales order", map[string]any{
					"error": err,
					"id":    salesOrder,
				})
				return err
			}

			if salesOrder.Status == "CANCELLED" {
				return errors.New("already_cancelled")
			}

			salesOrder.Status = "CANCELLED"
			if err := salesOrderRepository.Save(ctx, salesOrder); err != nil {
				s.logger.Error(ctx, "CancelOrder: Failed to update sales order", map[string]any{
					"error": err,
				})
				return err
			}

			stockMovements, err := stockMovementRepository.FetchList(
				ctx,
				stockMovementRepository.WithPreloadProduct(),
				stockMovementRepository.WithOrderID(salesOrder.ID),
			)
			if err != nil {
				s.logger.Error(ctx, "CancelOrder: Failed to fetch stock movements", map[string]any{
					"error": err,
				})
				return err
			}

			productIDs := make([]uint, 0, len(stockMovements))
			refundQty := map[uint]int{}
			for i := 0; i < len(stockMovements); i++ {
				id := stockMovements[i].ProductID
				productIDs = append(productIDs, id)
				refundQty[id] = stockMovements[i].Qty
			}
			products, err := productRepository.LockFetchList(
				ctx,
				productRepository.WithIDs(productIDs...),
			)
			if err != nil {
				s.logger.Error(ctx, "CancelOrder: Failed to fetch products", map[string]any{
					"error": err,
				})
				return err
			}
			for i := 0; i < len(products); i++ {
				id := products[i].ID
				qty, ok := refundQty[id]
				if ok {
					products[i].Stock += qty
				}
			}

			if err := productRepository.BulkUpdateStock(ctx, products); err != nil {
				s.logger.Error(ctx, "CancelOrder: Failed to restore product stocks", map[string]any{
					"error": err,
				})
				return err
			}

			return nil
		},
	)
}

func (s *SalesOrderService) FetchOrderDetail(ctx context.Context, salesOrderID uint) (*model.SalesOrder, error) {
	salesOrder, err := s.salesOrderRepository.FetchByID(ctx, salesOrderID)
	if err != nil {
		s.logger.Error(ctx, "FetchOrderDetail: Failed to fetch sales order", map[string]any{
			"error": err,
			"id":    salesOrder,
		})
		return nil, err
	}

	return salesOrder, nil
}
