package middleware

import (
	"rabbitmq-order-system/internal/observability"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// MetricsMiddleware เป็น middleware ที่ใช้สำหรับวัดระยะเวลาในการประมวลผลของแต่ละ HTTP request และบันทึกข้อมูลเหล่านั้นลงใน Prometheus metrics
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		// คำนวณระยะเวลาในการประมวลผลของ request
		duration := time.Since(start).Seconds()

		// แปลง status code เป็น string เพื่อใช้เป็น label ใน Prometheus metrics
		status := strconv.Itoa(c.Writer.Status())

		// บันทึกข้อมูลระยะเวลาในการประมวลผลของ request ลงใน Prometheus metrics โดยใช้ label method, path และ status
		observability.HTTPRequestDuration.
			WithLabelValues(
				c.Request.Method,
				c.FullPath(),
				status,
			).
			Observe(duration)
	}
}
