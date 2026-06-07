package service

import (
	"context"
	"rabbitmq-order-system/internal/domain"
	"rabbitmq-order-system/internal/observability"
	"rabbitmq-order-system/internal/port"
	"time"

	"github.com/google/uuid"
)

type OrderService struct {
	orderRepo port.OrderRepository
	publisher port.EventPublisher
}

func NewOrderService(
	orderRepo port.OrderRepository,
	publisher port.EventPublisher,
) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
		publisher: publisher,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, req domain.CreateOrderRequest) (*domain.Order, error) {
	now := time.Now()

	order := domain.Order{
		ID:           uuid.NewString(),
		CustomerName: req.CustomerName,
		ProductName:  req.ProductName,
		Quantity:     req.Quantity,
		Price:        req.Price,
		TotalAmount:  float64(req.Quantity) * req.Price,
		Status:       domain.OrderStatusPending,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	// นับจำนวนคำสั่งซื้อที่สร้างเพื่อไปแสดงผลใน Prometheus
	observability.OrdersCreatedTotal.Inc()

	event := domain.OrderCreatedEvent{
		EventID:   uuid.NewString(),
		EventType: domain.OrderCreatedEventType,
		OrderID:   order.ID,
		CreatedAt: now,
	}

	if s.publisher != nil {
		if err := s.publisher.Publish(ctx, domain.OrderCreatedEventType, event); err != nil {
			return nil, err
		}
	}

	return &order, nil
}

func (s *OrderService) GetOrderByID(ctx context.Context, id string) (*domain.Order, error) {
	return s.orderRepo.FindByID(ctx, id)
}

func (s *OrderService) ProcessOrder(ctx context.Context, orderID string) error {

	// วัดระยะเวลาในการประมวลผลของคำสั่งซื้อแต่ละรายการและบันทึกข้อมูลเหล่านั้นลงใน Prometheus metrics
	start := time.Now()
	defer func() {
		observability.OrderProcessingDuration.Observe(time.Since(start).Seconds())
	}()

	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status == domain.OrderStatusCompleted {
		return nil
	}

	if order.Status == domain.OrderStatusProcessing {
		return nil
	}

	if err := s.orderRepo.UpdateStatus(ctx, orderID, domain.OrderStatusProcessing); err != nil {
		return err
	}

	time.Sleep(5 * time.Second)

	if err := s.orderRepo.UpdateStatus(ctx, orderID, domain.OrderStatusCompleted); err != nil {
		return err
	}

	// นับจำนวนคำสั่งซื้อที่สำเร็จเพื่อไปแสดงผลใน Prometheus
	observability.OrdersCompletedTotal.Inc()

	return nil
}
