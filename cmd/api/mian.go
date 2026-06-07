package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"rabbitmq-order-system/internal/adapter/postgres"
	"rabbitmq-order-system/internal/adapter/rabbitmq"
	"rabbitmq-order-system/internal/config"

	"rabbitmq-order-system/internal/router"
	"rabbitmq-order-system/internal/service"
	"syscall"
	"time"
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

	publisher, err := rabbitmq.NewPublisher(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("connect rabbitmq error: %v", err)
	}
	defer publisher.Close()

	orderRepo := postgres.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, publisher)

	r := router.NewRouter(cfg, orderService)

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	go func() {
		log.Printf("service: %s", cfg.AppName)
		log.Printf("environment: %s", cfg.AppEnv)
		log.Printf("api server running on port %s", cfg.AppPort)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop
	log.Println("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		return
	}

	log.Println("server stopped gracefully")
}
