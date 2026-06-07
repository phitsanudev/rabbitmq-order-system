package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppName string `mapstructure:"APP_NAME"`
	AppPort string `mapstructure:"APP_PORT"`
	AppEnv  string `mapstructure:"APP_ENV"`

	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     int    `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`

	RabbitMQURL string `mapstructure:"RABBITMQ_URL"`

	OrderQueueName    string `mapstructure:"ORDER_QUEUE_NAME"`
	OrderRoutingKey   string `mapstructure:"ORDER_ROUTING_KEY"`
	WorkerConcurrency int    `mapstructure:"WORKER_CONCURRENCY"`

	OrderRetryQueueName string `mapstructure:"ORDER_RETRY_QUEUE_NAME"`
	OrderDLQName        string `mapstructure:"ORDER_DLQ_NAME"`
	MaxRetry            int    `mapstructure:"MAX_RETRY"`
	RetryTTLMS          int    `mapstructure:"RETRY_TTL_MS"`
	PrefetchCount       int    `mapstructure:"PREFETCH_COUNT"`
}

func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigFile(".env")
	v.SetConfigType("env")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefault(v)

	if err := v.ReadInConfig(); err != nil {
		// ไม่ return error เพื่อให้ตอน deploy อ่านจาก env ของ platform ได้
		// เช่น Render, Railway, Docker, Kubernetes
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setDefault(v *viper.Viper) {
	v.SetDefault("APP_NAME", "rabbitmq-order-system")
	v.SetDefault("APP_PORT", "8080")
	v.SetDefault("APP_ENV", "local")

	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", 5432)
	v.SetDefault("DB_USER", "app")
	v.SetDefault("DB_PASSWORD", "password")
	v.SetDefault("DB_NAME", "orderdb")

	v.SetDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")

	v.SetDefault("ORDER_QUEUE_NAME", "order.created.queue")
	v.SetDefault("ORDER_ROUTING_KEY", "order.created")
	v.SetDefault("WORKER_CONCURRENCY", 1)
	v.SetDefault("ORDER_RETRY_QUEUE_NAME", "order.retry.queue")
	v.SetDefault("ORDER_DLQ_NAME", "order.dlq.queue")
	v.SetDefault("MAX_RETRY", 3)
	v.SetDefault("RETRY_TTL_MS", 10000)
	v.SetDefault("PREFETCH_COUNT", 1)
}
