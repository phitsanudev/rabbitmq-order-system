package rabbitmq

import (
	"context"
	"encoding/json"
	"log"
	"rabbitmq-order-system/internal/domain"
	"rabbitmq-order-system/internal/observability"
	"rabbitmq-order-system/internal/port"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn           *amqp.Connection
	channel        *amqp.Channel
	queueName      string
	routingKey     string
	orderProcessor port.OrderProcessor
	maxRetry       int
	retryTTLMS     int
	prefetchCount  int
}

func NewConsumer(
	rabbitMQURL string,
	queueName string,
	routingKey string,
	orderProcessor port.OrderProcessor,
	maxRetry int,
	retryTTLMS int,
	prefetchCount int,
) (*Consumer, error) {
	conn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	if err := ch.Qos(
		prefetchCount,
		0,
		false,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	log.Printf("consumer qos configured: prefetch_count=%d", prefetchCount)

	if err := ch.ExchangeDeclare(
		OrderExchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	mainQueue, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	log.Printf("main queue declared: %s", mainQueue.Name)

	if err := ch.QueueBind(
		mainQueue.Name,
		routingKey,
		OrderExchange,
		false,
		nil,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	log.Printf("main queue bound: queue=%s exchange=%s routing_key=%s", mainQueue.Name, OrderExchange, routingKey)

	retryQueueName := "order.retry.queue"

	retryArgs := amqp.Table{
		"x-message-ttl":             int32(retryTTLMS),
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": queueName,
	}

	retryQueue, err := ch.QueueDeclare(
		retryQueueName,
		true,
		false,
		false,
		false,
		retryArgs,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	log.Printf("retry queue declared: %s ttl_ms=%d", retryQueue.Name, retryTTLMS)

	dlqQueueName := "order.dlq.queue"

	dlqQueue, err := ch.QueueDeclare(
		dlqQueueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	log.Printf("dlq queue declared: %s", dlqQueue.Name)

	return &Consumer{
		conn:           conn,
		channel:        ch,
		queueName:      mainQueue.Name,
		routingKey:     routingKey,
		orderProcessor: orderProcessor,
		maxRetry:       maxRetry,
		retryTTLMS:     retryTTLMS,
		prefetchCount:  prefetchCount,
	}, nil
}

func (c *Consumer) Start() error {
	msgs, err := c.channel.Consume(
		c.queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Printf("consumer waiting for messages queue=%s routing_key=%s", c.queueName, c.routingKey)

	for msg := range msgs {
		var event domain.OrderCreatedEvent

		if err := json.Unmarshal(msg.Body, &event); err != nil {
			log.Printf("invalid message body: %v", err)

			if pubErr := c.publishToQueue("order.dlq.queue", msg.Body, getRetryCount(msg)); pubErr != nil {
				log.Printf("publish invalid message to dlq failed: %v", pubErr)
				_ = msg.Nack(false, true)
				continue
			}

			_ = msg.Ack(false)
			continue
		}

		log.Printf("received order.created event_id=%s order_id=%s", event.EventID, event.OrderID)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := c.orderProcessor.ProcessOrder(ctx, event.OrderID)
		cancel()

		if err != nil {

			// นับจำนวนคำสั่งซื้อที่ล้มเหลวเพื่อไปแสดงผลใน Prometheus
			observability.OrdersFailedTotal.Inc()

			retryCount := getRetryCount(msg)

			log.Printf("process order failed order_id=%s retry=%d error=%v",
				event.OrderID,
				retryCount,
				err,
			)

			if retryCount >= c.maxRetry {
				if pubErr := c.publishToQueue("order.dlq.queue", msg.Body, retryCount); pubErr != nil {
					log.Printf("publish to dlq failed: %v", pubErr)
					_ = msg.Nack(false, true)
					continue
				}

				log.Printf("message moved to DLQ order_id=%s retry=%d", event.OrderID, retryCount)
				_ = msg.Ack(false)
				continue
			}

			if pubErr := c.publishToQueue("order.retry.queue", msg.Body, retryCount+1); pubErr != nil {
				log.Printf("publish to retry queue failed: %v", pubErr)
				_ = msg.Nack(false, true)
				continue
			}

			log.Printf("message moved to retry queue order_id=%s retry=%d wait_ms=%d",
				event.OrderID,
				retryCount+1,
				c.retryTTLMS,
			)

			_ = msg.Ack(false)
			continue
		}

		log.Printf("order processed successfully order_id=%s", event.OrderID)

		_ = msg.Ack(false)
	}

	return nil
}

func getRetryCount(msg amqp.Delivery) int {
	value, ok := msg.Headers["x-retry-count"]
	if !ok {
		return 0
	}

	switch v := value.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case uint8:
		return int(v)
	case uint16:
		return int(v)
	case uint32:
		return int(v)
	case uint64:
		return int(v)
	default:
		return 0
	}
}

func (c *Consumer) publishToQueue(queueName string, body []byte, retryCount int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return c.channel.PublishWithContext(
		ctx,
		"",
		queueName,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Headers: amqp.Table{
				"x-retry-count": retryCount,
			},
			Body: body,
		},
	)
}

func (c *Consumer) Close() {
	if c.channel != nil {
		_ = c.channel.Close()
	}

	if c.conn != nil {
		_ = c.conn.Close()
	}
}
