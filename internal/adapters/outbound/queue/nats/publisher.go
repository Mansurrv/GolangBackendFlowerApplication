package nats

import (
	"context"
	"time"

	"github.com/nats-io/nats.go"
)

type Publisher struct {
	js      nats.JetStreamContext
	timeout time.Duration
}

type PublisherConfig struct {
	Timeout time.Duration
}

func NewPublisher(js nats.JetStreamContext, cfg PublisherConfig) *Publisher {
	t := cfg.Timeout
	if t == 0 {
		t = 2 * time.Second
	}
	return &Publisher{js: js, timeout: t}
}

func (p *Publisher) Publish(ctx context.Context, subject string, payload []byte) error {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	_, err := p.js.PublishMsg(&nats.Msg{Subject: subject, Data: payload}, nats.Context(ctx))
	return err
}

