// Package response is the single writer of the API response envelope
// (Constitution IV): every request/response body is produced here —
// `{"success":true,"data":...,"error":null}` or
// `{"success":false,"data":null,"error":{"code","message","details"}}` —
// with the LOCKED error-code → HTTP-status mapping of specs/001 contract
// (errorStatuses). /health, /ping and /swagger are operational endpoints
// outside the envelope.
package response

import (
	"github.com/gin-gonic/gin"
)

type Envelope struct {
	Success bool      `json:"success"`
	Data    any       `json:"data"`
	Error   *APIError `json:"error"`
}

type APIError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	SKU       string `json:"sku,omitempty"`
	Available *int   `json:"available,omitempty"`
}

type EnvelopePagination struct {
	Envelope
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Success: true, Data: data})
}

func SuccessPagination(c *gin.Context, status int, data any, page, limit, total int) {
	c.JSON(status, EnvelopePagination{Success: true, Data: data, Page: page, Limit: limit, Total: total})
}

func Error(c *gin.Context, status int, err error) {
	ErrorWithCode(c, status, "REQUEST_ERROR", err.Error())
}

func ErrorWithCode(c *gin.Context, status int, code, message string) {
	c.JSON(status, Envelope{
		Success: false,
		Data:    nil,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}

func InsufficientStock(c *gin.Context, sku string, available int) {
	c.JSON(409, Envelope{
		Success: false,
		Data:    nil,
		Error: &APIError{
			Code:      "INSUFFICIENT_STOCK",
			Message:   "insufficient stock",
			SKU:       sku,
			Available: &available,
		},
	})
}
