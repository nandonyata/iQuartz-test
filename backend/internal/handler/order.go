package handler

import (
	"iquartz/internal/model"
	"iquartz/internal/service/orders"
	"iquartz/pkg/response"
	"net/http"
	"strconv"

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
		if err.Error() == "already_cancelled" {
			response.Error(c, http.StatusConflict, err)
			return
		}

		response.Error(c, http.StatusBadRequest, err)
		return
	}

	response.Success(c, http.StatusOK, salesOrder)
}
