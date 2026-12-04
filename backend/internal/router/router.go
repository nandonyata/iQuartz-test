package router

import (
	"iquartz/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	productHandler *handler.ProductHandler,
	orderHandler *handler.OrderHandler,
) {
	api := r.Group("/api")

	product := api.Group("/products")
	{
		product.GET("", productHandler.FetchList)
		product.POST("", productHandler.Create)
		product.PUT("/:id", productHandler.Update)
		product.DELETE("/:id", productHandler.Delete)
		product.POST("/:id/stock", productHandler.UpdateStock)
		product.POST("/:id/movements", productHandler.FetchHistory)
	}

	order := api.Group("/orders")
	{
		order.POST("", orderHandler.AddOrder)
		order.GET("/:id", orderHandler.FetchOrderDetail)
		order.POST("/:id/cancel", orderHandler.CancelOrder)
	}
}
