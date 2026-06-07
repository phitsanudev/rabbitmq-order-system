package port

import "context"

type OrderProcessor interface {
	ProcessOrder(ctx context.Context, orderID string) error
}
