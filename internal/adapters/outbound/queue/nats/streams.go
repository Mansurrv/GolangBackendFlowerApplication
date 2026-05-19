package nats

import (
	"context"
	"time"

	"github.com/nats-io/nats.go"
)

// EnsureStreams creates required JetStream streams if they don't exist.
func EnsureStreams(ctx context.Context, js nats.JetStreamContext) error {
	_, err := js.StreamInfo("FLOWERAPP_EVENTS")
	if err == nil {
		// Ensure subject wildcard matches nested subjects like "flowerapp.order.created".
		if si, sErr := js.StreamInfo("FLOWERAPP_EVENTS", nats.Context(ctx)); sErr == nil && si != nil {
			needsUpdate := true
			for _, subj := range si.Config.Subjects {
				if subj == "flowerapp.>" {
					needsUpdate = false
					break
				}
			}
			if needsUpdate {
				_, _ = js.UpdateStream(&nats.StreamConfig{
					Name:      "FLOWERAPP_EVENTS",
					Subjects:  []string{"flowerapp.>"},
					Storage:   nats.FileStorage,
					Retention: nats.LimitsPolicy,
					MaxAge:    7 * 24 * time.Hour,
				}, nats.Context(ctx))
			}
		}
		return ensureDedupeBucket(ctx, js)
	}
	if err != nats.ErrStreamNotFound {
		return err
	}

	_, err = js.AddStream(&nats.StreamConfig{
		Name:      "FLOWERAPP_EVENTS",
		Subjects:  []string{"flowerapp.>"},
		Storage:   nats.FileStorage,
		Retention: nats.LimitsPolicy,
		MaxAge:    7 * 24 * time.Hour,
	})
	if err != nil {
		return err
	}
	return ensureDedupeBucket(ctx, js)
}

func ensureDedupeBucket(ctx context.Context, js nats.JetStreamContext) error {
	_, err := js.KeyValue("FLOWERAPP_DEDUP")
	if err == nil {
		return nil
	}
	if err != nats.ErrBucketNotFound {
		return err
	}
	_, err = js.CreateKeyValue(&nats.KeyValueConfig{
		Bucket: "FLOWERAPP_DEDUP",
		TTL:    24 * time.Hour,
	})
	return err
}
