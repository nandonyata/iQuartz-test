package seed

import (
	"errors"
	"fmt"
	"iquartz/internal/model"
	"time"

	"gorm.io/gorm"
)

type orderItem struct {
	SKU string
	Qty int
}

func Seed(db *gorm.DB) error {
	products := []model.Product{
		{SKU: "WMS-001", Name: "Wireless Mouse", Price: 185000, Stock: 48, IsActive: true},
		{SKU: "KBD-001", Name: "Mechanical Keyboard", Price: 650000, Stock: 7, IsActive: true},
		{SKU: "MON-27-IPS", Name: "27-inch IPS Monitor", Price: 2800000, Stock: 12, IsActive: true},
		{SKU: "HUB-USBC-7", Name: "7-Port USB-C Hub", Price: 320000, Stock: 0, IsActive: true},
		{SKU: "STAND-ALU", Name: "Aluminum Laptop Stand", Price: 210000, Stock: 45, IsActive: true},
		{SKU: "CAB-USBC-1M", Name: "1m USB-C Cable", Price: 45000, Stock: 130, IsActive: true},
		{SKU: "CAM-1080", Name: "1080p Webcam", Price: 475000, Stock: 18, IsActive: true},
		{SKU: "HSET-USB-01", Name: "USB Headset", Price: 285000, Stock: 9, IsActive: true},
		{SKU: "PAD-XL-GRY", Name: "XL Desk Mat", Price: 95000, Stock: 60, IsActive: true},
		{SKU: "SSD-1TB-NVME", Name: "1TB NVMe SSD", Price: 1250000, Stock: 15, IsActive: true},
		{SKU: "DOCK-TB4", Name: "Thunderbolt 4 Dock", Price: 1850000, Stock: 4, IsActive: true},
		{SKU: "MON-24-FHD", Name: "24-inch Full HD Monitor", Price: 1600000, Stock: 0, IsActive: true},
		{SKU: "MON-17-FHD", Name: "17-inch Full HD Monitor", Price: 1300000, Stock: 0, IsActive: false},
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for i := range products {
			product := products[i]
			result := tx.Where("sku = ?", product.SKU).FirstOrCreate(&product)
			if result.Error != nil {
				return result.Error
			}
			if !products[i].IsActive {
				if err := tx.Model(&product).Update("is_active", false).Error; err != nil {
					return err
				}
			}

			if result.RowsAffected > 0 && product.Stock > 0 {
				note := "Initial seed inventory"
				if err := tx.Create(&model.StockMovement{
					ProductID: product.ID,
					Type:      "in",
					Qty:       product.Stock,
					Note:      &note,
				}).Error; err != nil {
					return err
				}
			}
		}

		if err := seedOrder(
			tx,
			"Seed: PT Nusantara Digital",
			[]orderItem{{SKU: "WMS-001", Qty: 2}, {SKU: "CAB-USBC-1M", Qty: 3}},
			false,
		); err != nil {
			return err
		}

		return seedOrder(
			tx,
			"Seed: Kedai Kopi Senja",
			[]orderItem{{SKU: "KBD-001", Qty: 1}},
			true,
		)
	})
}

func seedOrder(tx *gorm.DB, customer string, input []orderItem, cancelled bool) error {
	var existing model.SalesOrder
	err := tx.Where("customer = ?", customer).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	total := 0
	items := make([]model.SalesOrderItem, 0, len(input))
	products := make([]model.Product, 0, len(input))

	for _, inputItem := range input {
		var product model.Product
		if err := tx.Where("sku = ?", inputItem.SKU).First(&product).Error; err != nil {
			return err
		}
		if !cancelled && product.Stock < inputItem.Qty {
			return fmt.Errorf("not enough seed stock for %s", product.SKU)
		}

		total += product.Price * inputItem.Qty
		products = append(products, product)
		items = append(items, model.SalesOrderItem{
			SKU:       product.SKU,
			Qty:       inputItem.Qty,
			UnitPrice: product.Price,
		})
	}

	order := model.SalesOrder{Customer: customer, Status: model.OrderCreated, Total: total}
	if cancelled {
		cancelledAt := time.Now()
		order.Status = model.OrderCancelled
		order.CancelledAt = &cancelledAt
	}
	if err := tx.Create(&order).Error; err != nil {
		return err
	}

	for i := range items {
		items[i].OrderID = order.ID
	}
	if err := tx.Create(&items).Error; err != nil {
		return err
	}

	if cancelled {
		return nil
	}

	for i := range products {
		product := products[i]
		qty := input[i].Qty
		if err := tx.Model(&product).Update("stock", product.Stock-qty).Error; err != nil {
			return err
		}

		note := "Seed sample order"
		if err := tx.Create(&model.StockMovement{
			ProductID: product.ID,
			OrderID:   &order.ID,
			Type:      "out",
			Qty:       qty,
			Note:      &note,
		}).Error; err != nil {
			return err
		}
	}

	return nil
}
