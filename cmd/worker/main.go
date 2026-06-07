package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"rabbitmq-order-system/internal/adapter/postgres"
	"rabbitmq-order-system/internal/adapter/rabbitmq"
	"rabbitmq-order-system/internal/config"

	"rabbitmq-order-system/internal/service"
	"syscall"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config error: %v", err)
	}

	ctx := context.Background()

	db, err := postgres.NewPool(ctx, cfg)
	if err != nil {
		log.Fatalf("connect postgres error: %v", err)
	}
	defer db.Close()

	orderRepo := postgres.NewOrderRepository(db)

	// worker ไม่ได้ publish order.created เลยส่ง nil ได้ชั่วคราว
	orderService := service.NewOrderService(orderRepo, nil)

	consumer, err := rabbitmq.NewConsumer(
		cfg.RabbitMQURL,
		cfg.OrderQueueName,
		cfg.OrderRoutingKey,
		orderService,
		cfg.MaxRetry,
		cfg.RetryTTLMS,
		cfg.PrefetchCount,
	)
	if err != nil {
		log.Fatalf("connect rabbitmq consumer error: %v", err)
	}
	defer consumer.Close()

	go func() {
		if err := consumer.Start(); err != nil {
			log.Fatalf("consumer error: %v", err)
		}
	}()

	log.Println("worker started")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop
	log.Println("worker stopped gracefully")
}
