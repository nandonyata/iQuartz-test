package handler

import (
	"errors"
	"iquartz/internal/model"
	"iquartz/internal/service/orders"
	"iquartz/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderHandler struct {
	salesOrderService orders.SalesOrderServiceInterface
}

func NewOrderHandler(salesOrderService orders.SalesOrderServiceInterface) *OrderHandler {
	return &OrderHandler{
		salesOrderService: salesOrderService,
	}
}

func (h *OrderHandler) AddOrder(c *gin.Context) {
	ctx := c.Request.Context()

	var req model.SalesOrderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	salesOrder, err := h.salesOrderService.AddOrder(ctx, req)
	if err != nil {
		var insufficientStock *orders.InsufficientStockError
		if errors.As(err, &insufficientStock) {
			response.InsufficientStock(c, insufficientStock.SKU, insufficientStock.Available)
			return
		}

		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusCreated, salesOrder)
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	ctx := c.Request.Context()

	id_ := c.Param("id")
	id, err := strconv.Atoi(id_)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	err = h.salesOrderService.CancelOrder(ctx, uint(id))
	if err != nil {
		if err.Error() == "already_cancelled" {
			response.Error(c, http.StatusConflict, err)
			return
		}

		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusOK, "success cancelling order")
}

func (h *OrderHandler) FetchOrderDetail(c *gin.Context) {
	ctx := c.Request.Context()

	id_ := c.Param("id")
	id, err := strconv.Atoi(id_)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	salesOrder, err := h.salesOrderService.FetchOrderDetail(ctx, uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.ErrorWithCode(c, http.StatusNotFound, "ORDER_NOT_FOUND", "order not found")
			return
		}

		response.ErrorWithCode(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch order")
		return
	}

	response.Success(c, http.StatusOK, salesOrder)
}
