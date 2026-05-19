package nats

import (
	"context"
	"log"

	"github.com/nats-io/nats.go"
)

func LogJetStreamState(ctx context.Context, js nats.JetStreamContext) {
	if js == nil {
		log.Printf("nats inspect: jetstream is nil")
		return
	}

	si, err := js.StreamInfo("FLOWERAPP_EVENTS", nats.Context(ctx))
	if err != nil {
		log.Printf("nats inspect: stream FLOWERAPP_EVENTS: %v", err)
	} else if si != nil {
		log.Printf("nats inspect: stream FLOWERAPP_EVENTS: messages=%d bytes=%d consumers=%d", si.State.Msgs, si.State.Bytes, si.State.Consumers)
	}

	for name := range js.ConsumerNames("FLOWERAPP_EVENTS", nats.Context(ctx)) {
		ci, err := js.ConsumerInfo("FLOWERAPP_EVENTS", name, nats.Context(ctx))
		if err != nil {
			log.Printf("nats inspect: consumer %s: %v", name, err)
			continue
		}
		if ci == nil {
			continue
		}
		log.Printf(
			"nats inspect: consumer %s: delivered=%d ackFloor=%d pending=%d waiting=%d",
			name,
			ci.Delivered.Stream,
			ci.AckFloor.Stream,
			ci.NumPending,
			ci.NumWaiting,
		)
	}
}
