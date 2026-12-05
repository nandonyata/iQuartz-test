package main

import (
	"context"
	"errors"
	"fmt"
	"iquartz/internal/handler"
	"iquartz/internal/model"
	"iquartz/internal/repository"
	"iquartz/internal/router"
	"iquartz/internal/seed"
	"iquartz/internal/service/orders"
	"iquartz/internal/service/product"
	"iquartz/internal/service/stock_movement"
	"iquartz/pkg/config"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// @title           GrowReach API
// @version         1.0
// @description     This is the GrowReach API server.
// @host            localhost:8080
// @BasePath        /
func main() {
	// Setup Config
	var err error
	cfg, err := config.LoadConfig()
	if err != nil {
		panic("Failed to load configuration: " + err.Error())
	}

	// Setup Logger
	log := logrus.New()
	{
		logLevel, err := logrus.ParseLevel(cfg.Log.Level)
		if err != nil {
			logLevel = logrus.InfoLevel
		}
		log.SetLevel(logLevel)
		switch cfg.Log.Format {
		case "json":
			log.SetFormatter(&logrus.JSONFormatter{})
		case "text":
			fallthrough
		default:
			log.SetFormatter(&logrus.TextFormatter{
				FullTimestamp: true,
			})
		}
	}

	ctx := context.Background()

	var db *gorm.DB

	// Retry database connection up to 5 times
	for i := 1; i <= 5; i++ {
		db, err = gorm.Open(postgres.Open(cfg.Database.GetDSN()))
		if err == nil {
			break
		}
		log.Warn(ctx, fmt.Sprintf("Wait for postgres (attempt %d/5)...", i))
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatal(ctx, "Failed to connect to database", map[string]any{"error": err.Error()})
		panic(err)
	} else {
		log.Info(ctx, "Database connected successfully")

		// Auto generate tables in GORM
		if err := db.AutoMigrate(
			&model.Product{},
			&model.StockMovement{},
			&model.SalesOrder{},
			&model.SalesOrderItem{},
		); err != nil {
			log.Error(ctx, "Failed to auto migrate database", map[string]any{"error": err.Error()})
			panic(err)
		} else {
			log.Info(ctx, "Database auto migration completed")
		}

		if err := seed.Seed(db); err != nil {
			log.Error(ctx, "Failed to seed database", map[string]any{"error": err.Error()})
			panic(err)
		}
		log.Info(ctx, "Database seed completed")
	}

	// Setup Gin Router
	if cfg.Log.Level == "info" || cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())

	// Middleware to log requests with Request ID
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		log.Info(c.Request.Context(), "HTTP Request", map[string]any{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"latency":    duration.String(),
			"latency_ms": float64(duration.Milliseconds()),
		})
	})

	// Dependency Injection
	productRepository := repository.NewProductRepository(db)
	stockMovementRepository := repository.NewStockMovementRepository(db)
	salesOrderRepository := repository.NewSalesOrderRepository(db)

	productService := product.NewProductService(log, productRepository, stockMovementRepository)
	salesOrderService := orders.NewSalesOrderService(log, salesOrderRepository)
	stockMovementService := stock_movement.NewStockMovementService(log, stockMovementRepository)

	productHandler := handler.NewProductHandler(productService, stockMovementService)
	orderHandler := handler.NewOrderHandler(salesOrderService)

	// Register Routes separately
	router.SetupRoutes(
		r,
		productHandler,
		orderHandler,
	)

	// Setup HTTP Server
	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: r,
	}

	// Graceful Shutdown
	go func() {
		log.Info(ctx, "Starting server on port "+cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(ctx, "Server failed to start: "+err.Error())
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info(ctx, "Shutting down server...")

	// Context with timeout for shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal(ctx, "Server forced to shutdown: "+err.Error())
	}

	shutdown(
		ctx,
		log,
		db,
	)

	log.Info(ctx, "Server exiting")
}

func shutdown(
	ctx context.Context,
	logger *logrus.Logger,
	db *gorm.DB,
) {
	logger.Info(ctx, "Shutdown: running cleanup tasks...")

	// Close database connection if we had one
	if db != nil {
		if sqlDB, err := db.DB(); err == nil {
			logger.Info(ctx, "Closing database connection...")
			if err := sqlDB.Close(); err != nil {
				logger.Error(ctx, "Shutdown: Database connection close error", map[string]any{"error": err.Error()})
			}
		}
	}

	logger.Info(ctx, "Shutdown: all cleanup tasks completed")
}
