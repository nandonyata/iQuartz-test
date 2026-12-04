package orders

import (
	"context"
	"errors"
	"fmt"
	"iquartz/internal/model"
	"iquartz/internal/repository"

	"github.com/sirupsen/logrus"
)

type SalesOrderServiceInterface interface {
	AddOrder(ctx context.Context, in model.SalesOrderInput) (*model.SalesOrder, error)
}

type SalesOrderService struct {
	logger               *logrus.Logger
	salesOrderRepository repository.SalesOrderRepositoryInterface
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

func (s *SalesOrderService) AddOrder(ctx context.Context, in model.SalesOrderInput) (*model.SalesOrder, error) {
	var salesOrder *model.SalesOrder

	err := s.salesOrderRepository.Transaction(
		ctx,
		func(
			productRepository repository.ProductRepositoryInterface,
			stockMovementRepository repository.StockMovementRepositoryInterface,
			salesOrderItemRepository repository.SalesOrderItemRepositoryInterface,
		) error {
			// validate products
			productSKUs := make([]string, 0, len(in.Items))
			qtyContainer := map[string]int{}
			for i := 0; i < len(in.Items); i++ {
				productSKUs = append(productSKUs, in.Items[i].SKU)
				qtyContainer[in.Items[i].SKU] = in.Items[i].Qty
			}

			products, err := productRepository.FetchList(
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

			if len(products) != len(in.Items) {
				return errors.New("some products not found or might be inactive")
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
					return fmt.Errorf("qty for product %s is exceeding it's stock", sku)
				}

				products[i].Stock -= qty

				stockMovements = append(stockMovements, model.StockMovement{
					Type:      "out",
					Qty:       qty,
					Note:      nil,
					ProductID: int(products[i].ID),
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
			if err := s.salesOrderRepository.Save(ctx, salesOrder); err != nil {
				s.logger.Error(ctx, "AddOrder: Failed to create sales order", map[string]any{
					"error": err,
				})
				return err
			}

			for i := 0; i < len(salesOrderItems); i++ {
				salesOrderItems[i].OrderID = int(salesOrder.ID)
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
