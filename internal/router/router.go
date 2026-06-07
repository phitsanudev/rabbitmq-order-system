package router

import (
	"rabbitmq-order-system/internal/adapter/http/handler"
	"rabbitmq-order-system/internal/adapter/http/middleware"
	"rabbitmq-order-system/internal/config"

	"rabbitmq-order-system/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp" // สำหรับ Prometheus metrics endpoint
)

func NewRouter(cfg *config.Config, orderService *service.OrderService) *gin.Engine {
	r := gin.Default()

	// ใช้ MetricsMiddleware เพื่อวัดระยะเวลาในการประมวลผลของแต่ละ HTTP request และบันทึกข้อมูลเหล่านั้นลงใน Prometheus metrics
	r.Use(middleware.MetricsMiddleware())

	// เพิ่ม endpoint สำหรับ Prometheus metrics
	r.GET(
		"/metrics",
		gin.WrapH(promhttp.Handler()),
	)

	healthHandler := handler.NewHealthHandler(cfg)
	orderHandler := handler.NewOrderHandler(orderService)

	api := r.Group("/api/v1")
	{
		api.GET("/health", healthHandler.Check)

		api.POST("/orders", orderHandler.Create)
		api.GET("/orders/:id", orderHandler.GetByID)
	}

	return r
}
