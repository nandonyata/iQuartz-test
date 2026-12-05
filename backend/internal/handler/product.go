package handler

import (
	"errors"
	"iquartz/internal/model"
	"iquartz/internal/service/product"
	"iquartz/internal/service/stock_movement"
	"iquartz/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService       product.ProductServiceInterface
	stockMovementService stock_movement.StockMovementServiceInterface
}

func NewProductHandler(productService product.ProductServiceInterface, stockMovementService stock_movement.StockMovementServiceInterface) *ProductHandler {
	return &ProductHandler{
		productService:       productService,
		stockMovementService: stockMovementService,
	}
}

func (h *ProductHandler) FetchList(c *gin.Context) {
	ctx := c.Request.Context()

	var query model.ProductQuery
	if err := c.BindQuery(&query); err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	pagination, err := h.productService.FetchList(ctx, query)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.SuccessPagination(c, http.StatusOK, pagination.Data, query.PageNo, query.GetLimit(), int(pagination.TotalData))
}

func (h *ProductHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()

	var req model.ProductInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	err := h.productService.Create(ctx, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusCreated, "created")
}

func (h *ProductHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()

	id_ := c.Param("id")
	id, err := strconv.Atoi(id_)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	var req model.ProductUpdateInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	err = h.productService.Update(ctx, uint(id), req)
	if err != nil {
		if err.Error() == "product not found" {
			response.Error(c, http.StatusNotFound, err)
			return
		}

		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusOK, nil)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	ctx := c.Request.Context()

	id_ := c.Param("id")
	id, err := strconv.Atoi(id_)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	err = h.productService.Delete(ctx, uint(id))
	if err != nil {
		if err.Error() == "product has history" {
			response.Error(c, http.StatusConflict, err)
			return
		}
		if err.Error() == "product not found" {
			response.Error(c, http.StatusNotFound, err)
			return
		}

		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusNoContent, nil)
}

func (h *ProductHandler) UpdateStock(c *gin.Context) {
	ctx := c.Request.Context()

	id_ := c.Param("id")
	id, err := strconv.Atoi(id_)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	var req model.StockMovementInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	err = h.stockMovementService.UpdateStock(ctx, uint(id), req)
	if err != nil {
		if err.Error() == "product not found" {
			response.Error(c, http.StatusNotFound, err)
			return
		}
		var insufficientStock *stock_movement.InsufficientStockError
		if errors.As(err, &insufficientStock) {
			response.InsufficientStock(c, "", insufficientStock.Available)
			return
		}

		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusCreated, "created")
}

func (h *ProductHandler) FetchHistory(c *gin.Context) {
	ctx := c.Request.Context()

	id_ := c.Param("id")
	id, err := strconv.Atoi(id_)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	histories, err := h.stockMovementService.FetchHistoryList(ctx, uint(id))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusOK, histories)
}
