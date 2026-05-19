package main

import (
	"context"
	"log"
	"os"
	"time"

	outNATS "FlowerApplication/internal/adapters/outbound/queue/nats"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := outNATS.ConnectFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if conn == nil {
		log.Fatal("NATS_URL is not set")
	}
	defer conn.Close()

	outNATS.LogJetStreamState(ctx, conn.JS)

	_ = os.Stdout.Sync()
}
