// Package ups reads the UPS board over I2C and explains its state.
package ups

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/history"
)

const (
	HistoryPath = "storage/ups-history.db"

	refreshInterval = 10 * time.Second
	staleAfter      = 30 * time.Second
	// This many failed reads in a row mean the UPS does not respond.
	offlineAfterFails = 2
)

type Service struct {
	read    func() (*rawSnapshot, error)
	history *history.Store[HistoryPoint]

	mu            sync.RWMutex
	last          Response // last successful reading
	lastSuccessAt time.Time
	fails         int
	faultCode     string
}

func New(historyPath string) (*Service, error) {
	h, err := openHistory(historyPath)
	if err != nil {
		return nil, err
	}
	return &Service{read: readUPS, history: h}, nil
}

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	for {
		s.refresh()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) History(limit int) ([]HistoryPoint, error) { return s.history.Recent(limit) }

func (s *Service) refresh() {
	raw, err := s.read()
	if err != nil {
		s.mu.Lock()
		s.fails++
		s.faultCode = classifyReadError(err)
		first := s.fails == 1
		s.mu.Unlock()
		if first { // one line per outage, not one every ten seconds
			log.Printf("ups: %v", err)
		}
		return
	}

	now := time.Now()
	resp := raw.response(now)
	s.mu.Lock()
	if s.fails > 0 {
		log.Printf("ups: recovered after %d failed reads", s.fails)
	}
	s.last, s.lastSuccessAt, s.fails, s.faultCode = resp, now, 0, ""
	s.mu.Unlock()

	// A switched-off UPS reports zeros: do not pollute the history charts with them.
	if !resp.HasData {
		return
	}
	if err := s.history.Add(now, HistoryPoint{
		BatteryPercent: raw.BatteryPercent, CellDeltaMV: raw.CellDeltaMV(),
		Cell1MV: raw.Cell1MV, Cell2MV: raw.Cell2MV, Cell3MV: raw.Cell3MV, Cell4MV: raw.Cell4MV,
	}); err != nil {
		log.Printf("ups history: %v", err)
	}
}

func (s *Service) Snapshot() Response {
	s.mu.RLock()
	defer s.mu.RUnlock()

	resp := s.last
	resp.LastSuccessAt = s.lastSuccessAt
	// Cannot read the UPS right now: say so instead of presenting old numbers as live.
	if s.lastSuccessAt.IsZero() || s.fails >= offlineAfterFails || time.Since(s.lastSuccessAt) > staleAfter {
		resp.Stale = true
		resp.HasData = false
		resp.Status = faultStatus(s.faultCode)
	}
	return resp
}

func (s *Service) Battery() Battery {
	resp := s.Snapshot()
	// The old percentage would be misleading when the UPS cannot be read.
	if !resp.HasData {
		return Battery{Offline: true}
	}
	return Battery{Percent: &resp.Data.BatteryPercent}
}
