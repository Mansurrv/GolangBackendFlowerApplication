package nats

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"FlowerApplication/internal/usecase/notification"

	"github.com/nats-io/nats.go"
)

type OrderCreatedWorkerConfig struct {
	DurableName string
	FetchBatch  int
	FetchWait   time.Duration
	EnableNotification bool
}

type OrderCreatedWorker struct {
	js       nats.JetStreamContext
	kv       nats.KeyValue
	notifyUC *notification.UseCase
	cfg      OrderCreatedWorkerConfig
}

func NewOrderCreatedWorker(js nats.JetStreamContext, notifyUC *notification.UseCase, cfg OrderCreatedWorkerConfig) (*OrderCreatedWorker, error) {
	if js == nil {
		return nil, errors.New("jetstream is nil")
	}
	kv, err := js.KeyValue("FLOWERAPP_DEDUP")
	if err != nil {
		return nil, err
	}
	if cfg.DurableName == "" {
		cfg.DurableName = "flowerapp_order_created"
	}
	if cfg.FetchBatch <= 0 {
		cfg.FetchBatch = 10
	}
	if cfg.FetchWait == 0 {
		cfg.FetchWait = 2 * time.Second
	}
	return &OrderCreatedWorker{js: js, kv: kv, notifyUC: notifyUC, cfg: cfg}, nil
}

func (w *OrderCreatedWorker) Run(ctx context.Context) error {
	sub, err := w.js.PullSubscribe(
		"flowerapp.order.created",
		w.cfg.DurableName,
		nats.BindStream("FLOWERAPP_EVENTS"),
		nats.ManualAck(),
		nats.AckExplicit(),
	)
	if err != nil {
		return err
	}
	defer func() { _ = sub.Unsubscribe() }()

	type payload struct {
		OrderID   string `json:"orderId"`
		UserID    string `json:"userId"`
		FloristID string `json:"floristId"`
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		msgs, err := sub.Fetch(w.cfg.FetchBatch, nats.MaxWait(w.cfg.FetchWait))
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, nats.ErrTimeout) {
				continue
			}
			return err
		}

		for _, msg := range msgs {
			if msg == nil {
				continue
			}

			var p payload
			if err := json.Unmarshal(msg.Data, &p); err != nil || strings.TrimSpace(p.OrderID) == "" {
				log.Printf("nats worker: invalid order.created payload: %v", err)
				_ = msg.Ack()
				continue
			}

			dedupeKey := "order_created:" + p.OrderID
			_, err := w.kv.Create(dedupeKey, []byte("1"))
			if err != nil {
				if errors.Is(err, nats.ErrKeyExists) {
					_ = msg.Ack()
					continue
				}
				log.Printf("nats worker: dedupe create failed: %v", err)
				_ = msg.Nak()
				continue
			}

			if w.cfg.EnableNotification && w.notifyUC != nil && strings.TrimSpace(p.FloristID) != "" && strings.TrimSpace(p.UserID) != "" {
				// Optional side-effect; disabled by default to preserve current behavior.
				if _, err := w.notifyUC.Create(ctx, p.FloristID, p.UserID, "New order created: "+p.OrderID); err != nil {
					log.Printf("nats worker: notification create failed: %v", err)
				}
			}

			_ = msg.Ack()
		}
	}
}

