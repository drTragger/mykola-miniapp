package push

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

const (
	outboxPollInterval = 5 * time.Second
	// deliveryLease keeps Run away from a delivery that is still in progress.
	// It is longer than the HTTP timeout.
	deliveryLease = 30 * time.Second
)

// job is one message for one device. It stays in the database until it is
// delivered or given up, so a restart or reboot does not lose it.
type job struct {
	id       int64
	endpoint string
	payload  []byte
	attempts int
}

func (s *Service) enqueue(payload []byte) ([]job, error) {
	rows, err := s.db.Query(`INSERT INTO push_outbox (endpoint, payload, next_attempt_ms)
		SELECT endpoint, ?, ? FROM push_subscriptions RETURNING id, endpoint`,
		payload, time.Now().Add(deliveryLease).UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []job
	for rows.Next() {
		j := job{payload: payload}
		if err := rows.Scan(&j.id, &j.endpoint); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// Run repeats deliveries that failed or were interrupted, until ctx is done.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(outboxPollInterval)
	defer ticker.Stop()
	for {
		if err := s.retryDue(ctx); err != nil {
			log.Printf("push outbox: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) retryDue(ctx context.Context) error {
	for ctx.Err() == nil {
		var j job
		now := time.Now()
		err := s.db.QueryRow(`UPDATE push_outbox SET next_attempt_ms = ?
			WHERE id = (SELECT id FROM push_outbox WHERE next_attempt_ms <= ? ORDER BY id LIMIT 1)
			RETURNING id, endpoint, payload, attempts`,
			now.Add(deliveryLease).UnixMilli(), now.UnixMilli()).Scan(&j.id, &j.endpoint, &j.payload, &j.attempts)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		s.attempt(ctx, j)
	}
	return nil
}

// attempt tries once and either finishes the job or schedules the next try.
func (s *Service) attempt(ctx context.Context, j job) {
	retry, err := s.sendTo(ctx, j)
	if ctx.Err() != nil {
		return // shutting down: the lease runs out and the next start continues
	}
	if err != nil {
		log.Printf("push delivery failed (attempt %d): %v", j.attempts+1, err)
	}
	if retry && j.attempts < len(s.retries) {
		_, err = s.db.Exec(`UPDATE push_outbox SET attempts = attempts + 1, next_attempt_ms = ? WHERE id = ?`,
			time.Now().Add(s.retries[j.attempts]).UnixMilli(), j.id)
	} else {
		_, err = s.db.Exec(`DELETE FROM push_outbox WHERE id = ?`, j.id)
	}
	if err != nil {
		log.Printf("push outbox: %v", err)
	}
}

func (s *Service) sendTo(ctx context.Context, j job) (retry bool, err error) {
	var data string
	err = s.db.QueryRow(`SELECT data FROM push_subscriptions WHERE endpoint = ?`, j.endpoint).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil // unsubscribed in the meantime
	}
	if err != nil {
		return true, err
	}
	var sub webpush.Subscription
	if err := json.Unmarshal([]byte(data), &sub); err != nil {
		return false, err
	}
	return s.send(ctx, sub, j.payload)
}
