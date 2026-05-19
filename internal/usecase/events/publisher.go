package events

import "context"

// Publisher is a usecase-level port for publishing business events.
// Implementations live in adapters/outbound/queue.
type Publisher interface {
	Publish(ctx context.Context, subject string, payload []byte) error
}

type NoopPublisher struct{}

func (NoopPublisher) Publish(ctx context.Context, subject string, payload []byte) error {
	_ = ctx
	_ = subject
	_ = payload
	return nil
}

