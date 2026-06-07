package domain

import "time"

type OrderStatus string

const (
	OrderCreatedEventType = "order.created"
	OrderRetryRoutingKey  = "order.retry"
	OrderDLQRoutingKey    = "order.dlq"
)

const (
	OrderStatusPending    OrderStatus = "PENDING"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	OrderStatusCompleted  OrderStatus = "COMPLETED"
	OrderStatusFailed     OrderStatus = "FAILED"
)

type CreateOrderRequest struct {
	CustomerName string  `json:"customer_name" binding:"required"`
	ProductName  string  `json:"product_name" binding:"required"`
	Quantity     int     `json:"quantity" binding:"required,min=1"`
	Price        float64 `json:"price" binding:"required,gt=0"`
}

type Order struct {
	ID           string      `json:"id"`
	CustomerName string      `json:"customer_name"`
	ProductName  string      `json:"product_name"`
	Quantity     int         `json:"quantity"`
	Price        float64     `json:"price"`
	TotalAmount  float64     `json:"total_amount"`
	Status       OrderStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type OrderCreatedEvent struct {
	EventID   string    `json:"event_id"`
	EventType string    `json:"event_type"`
	OrderID   string    `json:"order_id"`
	CreatedAt time.Time `json:"created_at"`
}
