package nats

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"FlowerApplication/internal/adapters/outbound/email"
	outNATS "FlowerApplication/internal/adapters/outbound/queue/nats"

	natssrv "github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func startTestNATSServer(t *testing.T) (*natssrv.Server, string) {
	t.Helper()
	opts := &natssrv.Options{
		Port:      -1,
		JetStream: true,
		StoreDir:  t.TempDir(),
	}
	s, err := natssrv.NewServer(opts)
	require.NoError(t, err)

	go s.Start()
	require.True(t, s.ReadyForConnections(10*time.Second))
	return s, s.ClientURL()
}

type smtpCapture struct {
	mu       sync.Mutex
	messages []string
}

func (c *smtpCapture) add(msg string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = append(c.messages, msg)
}

func (c *smtpCapture) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.messages)
}

func startSMTPStub(t *testing.T, cap *smtpCapture) (addr string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(cn net.Conn) {
				defer cn.Close()
				_ = cn.SetDeadline(time.Now().Add(10 * time.Second))
				_, _ = cn.Write([]byte("220 localhost SMTP stub\r\n"))
				r := bufio.NewReader(cn)
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					cmd := strings.TrimSpace(line)
					upper := strings.ToUpper(cmd)
					switch {
					case strings.HasPrefix(upper, "EHLO") || strings.HasPrefix(upper, "HELO"):
						_, _ = cn.Write([]byte("250-localhost\r\n250 OK\r\n"))
					case strings.HasPrefix(upper, "MAIL FROM"):
						_, _ = cn.Write([]byte("250 OK\r\n"))
					case strings.HasPrefix(upper, "RCPT TO"):
						_, _ = cn.Write([]byte("250 OK\r\n"))
					case upper == "DATA":
						_, _ = cn.Write([]byte("354 End data with <CR><LF>.<CR><LF>\r\n"))
						var b strings.Builder
						for {
							l, err := r.ReadString('\n')
							if err != nil {
								return
							}
							if l == ".\r\n" {
								break
							}
							b.WriteString(l)
						}
						cap.add(b.String())
						_, _ = cn.Write([]byte("250 OK\r\n"))
					case upper == "QUIT":
						_, _ = cn.Write([]byte("221 Bye\r\n"))
						return
					default:
						_, _ = cn.Write([]byte("250 OK\r\n"))
					}
				}
			}(conn)
		}
	}()

	return ln.Addr().String()
}

func TestOrderCreatedWorker_NATSToSMTP(t *testing.T) {
	srv, url := startTestNATSServer(t)
	defer srv.Shutdown()

	nc, err := nats.Connect(url)
	require.NoError(t, err)
	defer nc.Close()

	js, err := nc.JetStream()
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	require.NoError(t, outNATS.EnsureStreams(ctx, js))

	cap := &smtpCapture{}
	smtpAddr := startSMTPStub(t, cap)
	host, portStr, err := net.SplitHostPort(smtpAddr)
	require.NoError(t, err)
	var port int
	_, err = fmt.Sscanf(portStr, "%d", &port)
	require.NoError(t, err)

	sender := email.NewSMTPSender(host, port, "", "", "orders@local.test", true, false, false)

	worker, err := NewOrderCreatedWorker(js, nil, OrderCreatedWorkerConfig{
		EnableEmail:    true,
		EmailRecipient: "dev@example.com",
		EmailSubject:   "New order created",
		FetchBatch:     1,
		FetchWait:      200 * time.Millisecond,
	}, sender)
	require.NoError(t, err)

	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()
	go func() { _ = worker.Run(runCtx) }()

	// Publish an event the worker subscribes to.
	_, err = js.Publish("flowerapp.order.created", []byte(`{"orderId":"o1","userId":"u1","floristId":"f1"}`))
	require.NoError(t, err)

	// Wait for the SMTP stub to capture a message.
	require.Eventually(t, func() bool { return cap.count() >= 1 }, 5*time.Second, 50*time.Millisecond)
}
