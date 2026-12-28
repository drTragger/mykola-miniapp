// Package push delivers Web Push notifications and watches for finished downloads.
package push

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/drTragger/mykola-miniapp/internal/store"
)

const (
	LevelInfo     = "info"
	LevelSuccess  = "success"
	LevelWarning  = "warning"
	LevelCritical = "critical"
)

type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag,omitempty"`

	// Shown only on the notifications page, not sent in the push.
	Source string `json:"-"`
	Level  string `json:"-"`
	Image  string `json:"-"`
}

type Service struct {
	db         *sql.DB
	subject    string
	publicKey  string
	privateKey string
	client     *http.Client
	retries    []time.Duration
}

func New(db *sql.DB, subject string) (*Service, error) {
	s := &Service{
		db: db, subject: subject,
		client:  &http.Client{Timeout: 15 * time.Second},
		retries: []time.Duration{15 * time.Second, 2 * time.Minute, 10 * time.Minute},
	}

	saved, err := store.GetKV(db, "vapid")
	if err != nil {
		return nil, err
	}
	var keys [2]string // private, public
	if saved == "" {
		if keys[0], keys[1], err = webpush.GenerateVAPIDKeys(); err != nil {
			return nil, err
		}
		data, _ := json.Marshal(keys)
		if err := store.SetKV(db, "vapid", string(data)); err != nil {
			return nil, err
		}
	} else if err := json.Unmarshal([]byte(saved), &keys); err != nil {
		return nil, err
	}
	s.privateKey, s.publicKey = keys[0], keys[1]
	return s, nil
}

func (s *Service) PublicKey() string { return s.publicKey }

func (s *Service) Subscribe(sub webpush.Subscription) error {
	u, err := url.Parse(sub.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || sub.Keys.Auth == "" || sub.Keys.P256dh == "" {
		return errors.New("invalid push subscription")
	}
	data, err := json.Marshal(sub)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO push_subscriptions (endpoint, data, created_at) VALUES (?, ?, ?)
		ON CONFLICT(endpoint) DO UPDATE SET data = excluded.data`, sub.Endpoint, string(data), time.Now().Unix())
	return err
}

func (s *Service) Unsubscribe(endpoint string) error {
	_, err := s.db.Exec(`DELETE FROM push_subscriptions WHERE endpoint = ?`, endpoint)
	return err
}

// Broadcast saves the message to the inbox and starts delivery to every subscribed device, retrying temporary failures.
func (s *Service) Broadcast(ctx context.Context, msg Message) error {
	_, err := s.broadcast(ctx, msg)
	return err
}

// BroadcastWait also waits, up to timeout, for the first delivery attempts to finish.
// UPS alerts need this: the host may power off right after the request returns.
func (s *Service) BroadcastWait(ctx context.Context, msg Message, timeout time.Duration) error {
	attempts, err := s.broadcast(ctx, msg)
	if err != nil {
		return err
	}
	done := make(chan struct{})
	go func() {
		attempts.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(timeout):
	}
	return nil
}

// broadcast returns a group that completes once every device was tried once.
func (s *Service) broadcast(ctx context.Context, msg Message) (*sync.WaitGroup, error) {
	attempts := &sync.WaitGroup{}
	payload, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	if err := s.record(msg); err != nil {
		log.Printf("save notification: %v", err)
	}
	rows, err := s.db.Query(`SELECT data FROM push_subscriptions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var data string
		var sub webpush.Subscription
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(data), &sub); err != nil {
			return nil, err
		}
		attempts.Add(1)
		go s.deliver(ctx, sub, payload, attempts.Done)
	}
	return attempts, rows.Err()
}

func (s *Service) deliver(ctx context.Context, sub webpush.Subscription, payload []byte, attempted func()) {
	for attempt := 0; ; attempt++ {
		retry, err := s.send(ctx, sub, payload)
		if attempt == 0 {
			attempted()
		}
		if err == nil {
			return
		}
		log.Printf("push delivery failed (attempt %d): %v", attempt+1, err)
		if !retry || attempt >= len(s.retries) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(s.retries[attempt]):
		}
	}
}

func (s *Service) send(ctx context.Context, sub webpush.Subscription, payload []byte) (retry bool, err error) {
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &sub, &webpush.Options{
		HTTPClient: s.client, Subscriber: s.subject, TTL: 24 * 60 * 60, Urgency: webpush.UrgencyHigh,
		VAPIDPublicKey: s.publicKey, VAPIDPrivateKey: s.privateKey,
	})
	if err != nil {
		// url.Error embeds the endpoint, which is a capability URL: keep it out of the logs.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return true, err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode < 300:
		return false, nil
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		if err := s.Unsubscribe(sub.Endpoint); err != nil {
			return false, err
		}
		return false, errors.New("subscription expired and was removed")
	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
			fmt.Errorf("push service: %s %s", resp.Status, body)
	}
}
