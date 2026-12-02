package webpush

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/domain"

	"code.dny.dev/ssrf"
	push "github.com/SherClockHolmes/webpush-go"
)

const (
	maxDrainBytes = 4096
	pushTopic     = "fridge-daily"
)

type Client struct {
	cfg        config.Push
	httpClient *http.Client
}

func New(cfg config.Push) *Client {
	s := ssrf.New()

	dialer := &net.Dialer{
		Control: s.Safe,
	}

	transport := &http.Transport{
		DialContext:         dialer.DialContext,
		TLSHandshakeTimeout: cfg.RequestTimeout,
	}

	return &Client{cfg: cfg, httpClient: &http.Client{
		Timeout:   cfg.RequestTimeout,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

func (c *Client) Send(ctx context.Context, message domain.PushMessage) error {
	subscription := &push.Subscription{
		Endpoint: message.Subscription.Endpoint,
		Keys: push.Keys{
			P256dh: message.Subscription.P256DH,
			Auth:   message.Subscription.Auth,
		},
	}

	response, err := push.SendNotificationWithContext(ctx, message.Payload, subscription, &push.Options{
		Subscriber:      c.cfg.Subject,
		VAPIDPublicKey:  c.cfg.PublicKey,
		VAPIDPrivateKey: c.cfg.PrivateKey,
		HTTPClient:      c.httpClient,
		TTL:             max(1, int(message.TTL.Seconds())),
		Topic:           pushTopic,
		Urgency:         push.UrgencyNormal,
	})
	if err != nil {
		return fmt.Errorf("send notification: %w", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxDrainBytes))

	switch {
	case response.StatusCode == http.StatusNotFound, response.StatusCode == http.StatusGone:
		return domain.ErrGone
	case response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices:
		return fmt.Errorf("send notification: push provider returned HTTP %d", response.StatusCode)
	}

	return nil
}
