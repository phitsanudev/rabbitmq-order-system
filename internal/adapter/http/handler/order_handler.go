package handler

import (
	"net/http"
	"rabbitmq-order-system/internal/domain"
	"rabbitmq-order-system/internal/response"
	"rabbitmq-order-system/internal/service"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req domain.CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	order, err := h.orderService.CreateOrder(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to create order", err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "order created", order)
}

func (h *OrderHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	order, err := h.orderService.GetOrderByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "order not found", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "order found", order)
}
