package mailer

import (
	"altune/go-api/internal/auth/internal/ports"
	"altune/go-api/internal/shared/clock"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

type Settings struct {
	Host       string
	Port       int
	User       string
	Pass       string
	From       string
	SenderName string
	Timeout    time.Duration
}

type SMTP struct {
	s   Settings
	now clock.Func
}

const (
	implicitTLSPort = 465
	boundaryBytes   = 12
)

var (
	errSettings = errors.New("auth: the mailer needs a host, a port, a sender address, a clock and a timeout")
	errHeader   = errors.New("auth: a mail header holds a line break")
)

func New(s Settings, now clock.Func) (*SMTP, error) {
	if s.Host == "" || s.Port <= 0 || s.From == "" || s.Timeout <= 0 || now == nil {
		return nil, errSettings
	}
	return &SMTP{s: s, now: now}, nil
}

func (m *SMTP) tlsConfig() *tls.Config {
	return &tls.Config{ServerName: m.s.Host, MinVersion: tls.VersionTLS12}
}

func (m *SMTP) connect(ctx context.Context) (net.Conn, error) {
	address := net.JoinHostPort(m.s.Host, strconv.Itoa(m.s.Port))
	dialer := &net.Dialer{Timeout: m.s.Timeout}
	var conn net.Conn
	var err error
	switch m.s.Port {
	case implicitTLSPort:
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: m.tlsConfig()}).DialContext(ctx, "tcp", address)
	default:
		conn, err = dialer.DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	return conn, nil
}

func (m *SMTP) open(ctx context.Context) (*smtp.Client, error) {
	conn, err := m.connect(ctx)
	if err != nil {
		return nil, err
	}
	if err := conn.SetDeadline(m.now().Add(m.s.Timeout)); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("deadline: %w", err)
	}
	client, err := smtp.NewClient(conn, m.s.Host)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("greeting: %w", err)
	}
	if err := m.secure(client); err != nil {
		_ = client.Close()
		return nil, err
	}
	return client, nil
}

func (m *SMTP) secure(client *smtp.Client) error {
	if m.s.Port == implicitTLSPort {
		return nil
	}
	if ok, _ := client.Extension("STARTTLS"); !ok {
		return nil
	}
	if err := client.StartTLS(m.tlsConfig()); err != nil {
		return fmt.Errorf("starttls: %w", err)
	}
	return nil
}

func (m *SMTP) login(client *smtp.Client) error {
	if m.s.User == "" {
		return nil
	}
	if err := client.Auth(smtp.PlainAuth("", m.s.User, m.s.Pass, m.s.Host)); err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	return nil
}

func (m *SMTP) Send(ctx context.Context, mail ports.Mail) error {
	body, err := m.compose(mail)
	if err != nil {
		return err
	}
	client, err := m.open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()
	if err := m.login(client); err != nil {
		return err
	}
	return m.deliver(client, string(mail.To), body)
}

func (m *SMTP) deliver(client *smtp.Client, to string, body []byte) error {
	if err := client.Mail(m.s.From); err != nil {
		return fmt.Errorf("sender: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("recipient: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("data: %w", err)
	}
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("finish: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("quit: %w", err)
	}
	return nil
}

func (m *SMTP) compose(mail ports.Mail) ([]byte, error) {
	for _, field := range []string{string(mail.To), mail.Subject, m.s.From, m.s.SenderName} {
		if strings.ContainsAny(field, "\r\n") {
			return nil, errHeader
		}
	}
	marker := make([]byte, boundaryBytes)
	if _, err := rand.Read(marker); err != nil {
		return nil, fmt.Errorf("boundary: %w", err)
	}
	boundary := "b" + hex.EncodeToString(marker)
	from := m.s.From
	if m.s.SenderName != "" {
		from = mime.QEncoding.Encode("utf-8", m.s.SenderName) + " <" + m.s.From + ">"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\n", from, mail.To, mime.QEncoding.Encode("utf-8", mail.Subject))
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%s\r\n\r\n", boundary)
	fmt.Fprintf(&b, "--%s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n", boundary, crlf(mail.Text))
	fmt.Fprintf(&b, "--%s\r\nContent-Type: text/html; charset=utf-8\r\n\r\n%s\r\n--%s--\r\n", boundary, crlf(mail.HTML), boundary)
	return []byte(b.String()), nil
}

func crlf(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
}
