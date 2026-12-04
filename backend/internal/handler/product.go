package handler

import (
	"iquartz/internal/model"
	"iquartz/internal/service/product"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService product.ProductServiceInterface
}

func NewProductHandler(productService product.ProductServiceInterface) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

func (h *ProductHandler) FetchList(c *gin.Context) {
	ctx := c.Request.Context()

	var query model.ProductQuery
	if err := c.BindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	products, err := h.productService.FetchList(ctx, query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}
