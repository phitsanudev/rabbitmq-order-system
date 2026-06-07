package handler

import (
	"net/http"
	"rabbitmq-order-system/internal/config"
	"rabbitmq-order-system/internal/response"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	cfg *config.Config
}

func NewHealthHandler(cfg *config.Config) *HealthHandler {
	return &HealthHandler{
		cfg: cfg,
	}
}

func (h *HealthHandler) Check(c *gin.Context) {
	data := gin.H{
		"service": h.cfg.AppName,
		"env":     h.cfg.AppEnv,
		"status":  "ok",
	}

	response.Success(c, http.StatusOK, "service is healthy", data)
}
