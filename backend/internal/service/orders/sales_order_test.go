package orders_test

import (
	"context"
	"errors"
	"fmt"
	"iquartz/internal/model"
	"iquartz/internal/repository"
	"iquartz/internal/service/orders"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN to run PostgreSQL integration tests")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Product{},
		&model.StockMovement{},
		&model.SalesOrder{},
		&model.SalesOrderItem{},
	); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	return db
}

func createTestProduct(t *testing.T, db *gorm.DB, sku string, price, stock int) model.Product {
	t.Helper()

	product := model.Product{
		SKU:      sku,
		Name:     "Order test product",
		Price:    price,
		Stock:    stock,
		IsActive: true,
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatalf("create test product: %v", err)
	}

	t.Cleanup(func() {
		db.Unscoped().Where("product_id = ?", product.ID).Delete(&model.StockMovement{})
		db.Unscoped().Delete(&product)
	})

	return product
}

func newOrderService(db *gorm.DB) orders.SalesOrderServiceInterface {
	return orders.NewSalesOrderService(logrus.New(), repository.NewSalesOrderRepository(db))
}

func cleanupOrders(t *testing.T, db *gorm.DB, customer string) {
	t.Helper()

	t.Cleanup(func() {
		var orderIDs []uint
		db.Model(&model.SalesOrder{}).Where("customer = ?", customer).Pluck("id", &orderIDs)
		if len(orderIDs) == 0 {
			return
		}
		db.Unscoped().Where("order_id IN ?", orderIDs).Delete(&model.StockMovement{})
		db.Unscoped().Where("order_id IN ?", orderIDs).Delete(&model.SalesOrderItem{})
		db.Unscoped().Where("id IN ?", orderIDs).Delete(&model.SalesOrder{})
	})
}

func TestAddOrder_InsufficientStockWritesNothing(t *testing.T) {
	db := openTestDB(t)
	suffix := fmt.Sprint(time.Now().UnixNano())
	available := createTestProduct(t, db, "TEST-ORDER-AVAILABLE-"+suffix, 10000, 5)
	insufficient := createTestProduct(t, db, "TEST-ORDER-INSUFFICIENT-"+suffix, 25000, 1)
	customer := "TEST-ORDER-ATOMIC-" + suffix
	cleanupOrders(t, db, customer)

	_, err := newOrderService(db).AddOrder(context.Background(), model.SalesOrderInput{
		Customer: customer,
		Items: []model.SalesOrderItemInput{
			{SKU: available.SKU, Qty: 2},
			{SKU: insufficient.SKU, Qty: 2},
		},
	})

	var insufficientStock *orders.InsufficientStockError
	if !errors.As(err, &insufficientStock) {
		t.Fatalf("expected insufficient stock error, got %v", err)
	}
	if insufficientStock.SKU != insufficient.SKU || insufficientStock.Available != 1 {
		t.Errorf("unexpected insufficient stock error: %#v", insufficientStock)
	}

	for _, product := range []model.Product{available, insufficient} {
		var saved model.Product
		if err := db.First(&saved, product.ID).Error; err != nil {
			t.Fatalf("read product: %v", err)
		}
		if saved.Stock != product.Stock {
			t.Errorf("stock for %s = %d, want %d", product.SKU, saved.Stock, product.Stock)
		}
	}

	var orderCount, movementCount int64
	if err := db.Model(&model.SalesOrder{}).Where("customer = ?", customer).Count(&orderCount).Error; err != nil {
		t.Fatalf("count orders: %v", err)
	}
	if err := db.Model(&model.StockMovement{}).Where("product_id IN ?", []uint{available.ID, insufficient.ID}).Count(&movementCount).Error; err != nil {
		t.Fatalf("count movements: %v", err)
	}
	if orderCount != 0 || movementCount != 0 {
		t.Errorf("orders = %d, movements = %d; want 0 and 0", orderCount, movementCount)
	}
}

func TestAddOrder_WritesMovementsAndUpdatesStock(t *testing.T) {
	db := openTestDB(t)
	suffix := fmt.Sprint(time.Now().UnixNano())
	first := createTestProduct(t, db, "TEST-ORDER-FIRST-"+suffix, 10000, 5)
	second := createTestProduct(t, db, "TEST-ORDER-SECOND-"+suffix, 25000, 8)
	customer := "TEST-ORDER-HAPPY-" + suffix
	cleanupOrders(t, db, customer)

	order, err := newOrderService(db).AddOrder(context.Background(), model.SalesOrderInput{
		Customer: customer,
		Items: []model.SalesOrderItemInput{
			{SKU: first.SKU, Qty: 2},
			{SKU: second.SKU, Qty: 3},
		},
	})
	if err != nil {
		t.Fatalf("add order: %v", err)
	}
	if order.Total != 95000 {
		t.Errorf("total = %d, want 95000", order.Total)
	}
	if len(order.Items) != 2 {
		t.Errorf("order item count = %d, want 2", len(order.Items))
	}

	for _, expected := range []struct {
		product model.Product
		stock   int
	}{
		{first, 3}, {second, 5},
	} {
		var saved model.Product
		if err := db.First(&saved, expected.product.ID).Error; err != nil {
			t.Fatalf("read product: %v", err)
		}
		if saved.Stock != expected.stock {
			t.Errorf("stock for %s = %d, want %d", expected.product.SKU, saved.Stock, expected.stock)
		}
	}

	var movementCount int64
	if err := db.Model(&model.StockMovement{}).Where("order_id = ?", order.ID).Count(&movementCount).Error; err != nil {
		t.Fatalf("count movements: %v", err)
	}
	if movementCount != 2 {
		t.Errorf("movement count = %d, want 2", movementCount)
	}
}

func TestAddOrder_ConcurrentOrdersNeverOversell(t *testing.T) {
	db := openTestDB(t)
	suffix := fmt.Sprint(time.Now().UnixNano())
	product := createTestProduct(t, db, "TEST-ORDER-CONCURRENT-"+suffix, 10000, 1)
	service := newOrderService(db)

	results := make(chan error, 2)
	var group sync.WaitGroup
	for index := range 2 {
		customer := fmt.Sprintf("TEST-ORDER-CONCURRENT-%s-%d", suffix, index)
		cleanupOrders(t, db, customer)
		group.Add(1)
		go func(customer string) {
			defer group.Done()
			_, err := service.AddOrder(context.Background(), model.SalesOrderInput{
				Customer: customer,
				Items:    []model.SalesOrderItemInput{{SKU: product.SKU, Qty: 1}},
			})
			results <- err
		}(customer)
	}
	group.Wait()
	close(results)

	successes := 0
	insufficient := 0
	for err := range results {
		if err == nil {
			successes++
			continue
		}

		var insufficientStock *orders.InsufficientStockError
		if errors.As(err, &insufficientStock) {
			insufficient++
			continue
		}
		t.Fatalf("unexpected concurrent order error: %v", err)
	}
	if successes != 1 || insufficient != 1 {
		t.Fatalf("successes = %d, insufficient = %d; want 1 and 1", successes, insufficient)
	}

	var saved model.Product
	if err := db.First(&saved, product.ID).Error; err != nil {
		t.Fatalf("read product: %v", err)
	}
	if saved.Stock != 0 {
		t.Errorf("stock = %d, want 0", saved.Stock)
	}
}
