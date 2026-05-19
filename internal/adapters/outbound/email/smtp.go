package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

type SMTPSender struct {
	host        string
	port        int
	username    string
	password    string
	from        string
	skipTLS     bool
	startTLS    bool
	implicitTLS bool
}

func NewSMTPSender(host string, port int, username, password, from string, skipTLS bool, startTLS bool, implicitTLS bool) *SMTPSender {
	return &SMTPSender{
		host:        host,
		port:        port,
		username:    username,
		password:    password,
		from:        from,
		skipTLS:     skipTLS,
		startTLS:    startTLS,
		implicitTLS: implicitTLS,
	}
}

func NewSMTPSenderFromEnv() (Sender, error) {
	host := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	if host == "" {
		return nil, nil
	}
	port := 587
	if p := strings.TrimSpace(os.Getenv("SMTP_PORT")); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			port = v
		}
	}
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if from == "" {
		from = user
	}
	skipTLS := strings.EqualFold(strings.TrimSpace(os.Getenv("SMTP_SKIP_TLS")), "true")
	startTLS := strings.EqualFold(strings.TrimSpace(os.Getenv("SMTP_STARTTLS")), "true")
	implicitTLS := strings.EqualFold(strings.TrimSpace(os.Getenv("SMTP_IMPLICIT_TLS")), "true")

	// Sensible defaults:
	// - Port 587 typically uses STARTTLS.
	// - Port 465 typically uses implicit TLS.
	if !skipTLS && port == 587 && !implicitTLS {
		startTLS = true
	}
	if !skipTLS && port == 465 {
		implicitTLS = true
		startTLS = false
	}

	return NewSMTPSender(host, port, user, pass, from, skipTLS, startTLS, implicitTLS), nil
}

func (s *SMTPSender) Send(ctx context.Context, to, subject, body string) error {
	if to == "" {
		return fmt.Errorf("empty recipient")
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n\r\n%s", s.from, to, subject, body)
	addr := fmt.Sprintf("%s:%d", s.host, s.port)

	// If explicit skipTLS (or commonly port 25), use plain SendMail
	if s.skipTLS || s.port == 25 {
		var auth smtp.Auth
		if strings.TrimSpace(s.username) != "" {
			auth = smtp.PlainAuth("", s.username, s.password, s.host)
		}
		return smtp.SendMail(addr, auth, s.from, []string{to}, []byte(msg))
	}

	d := net.Dialer{Timeout: 5 * time.Second}

	var conn net.Conn
	var err error
	if s.implicitTLS {
		conn, err = tls.DialWithDialer(&d, "tcp", addr, &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = d.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	defer c.Quit()

	if s.startTLS {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
				return err
			}
		}
	}

	if strings.TrimSpace(s.username) != "" {
		auth := smtp.PlainAuth("", s.username, s.password, s.host)
		if err := c.Auth(auth); err != nil {
			return err
		}
	}

	if err := c.Mail(s.from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
