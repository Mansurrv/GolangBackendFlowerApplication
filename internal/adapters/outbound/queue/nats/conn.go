package nats

import (
	"context"
	"crypto/tls"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

type Conn struct {
	NC *nats.Conn
	JS nats.JetStreamContext
}

func ConnectFromEnv(ctx context.Context) (*Conn, error) {
	raw := strings.TrimSpace(os.Getenv("NATS_URL"))
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}

	opts := []nats.Option{
		nats.Name("flowerapp"),
		nats.Timeout(5 * time.Second),
		nats.ReconnectWait(500 * time.Millisecond),
		nats.MaxReconnects(-1),
	}

	// Support nats:// and tls via "tls" query or "wss"/"tls" schemes if provided by platform.
	q := u.Query()
	if strings.ToLower(q.Get("tls")) == "true" {
		opts = append(opts, nats.Secure(&tls.Config{MinVersion: tls.VersionTLS12}))
	}

	nc, err := nats.Connect(raw, opts...)
	if err != nil {
		return nil, err
	}

	js, err := nc.JetStream(nats.Context(ctx))
	if err != nil {
		nc.Close()
		return nil, err
	}

	return &Conn{NC: nc, JS: js}, nil
}

func (c *Conn) Close() {
	if c == nil || c.NC == nil {
		return
	}
	c.NC.Drain()
	c.NC.Close()
}

