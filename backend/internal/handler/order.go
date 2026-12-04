package handler

import (
	"iquartz/internal/model"
	"iquartz/internal/service/orders"
	"iquartz/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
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
		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusCreated, salesOrder)
}
