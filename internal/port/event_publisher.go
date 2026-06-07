package port

import "context"

type EventPublisher interface {
	Publish(ctx context.Context, routingKey string, payload any) error
}
