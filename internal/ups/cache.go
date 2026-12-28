package ups

import (
	"context"
	"log"
	"sync"
	"time"
)

const (
	staleAfter = 30 * time.Second
	// offlineAfterFails consecutive failed refreshes mark the UPS as not responding.
	offlineAfterFails = 2
)

var (
	cacheMu          sync.RWMutex
	cached           Response
	cacheReady       bool
	backgroundRun    sync.Once
	lastSuccessAt    time.Time
	lastRefreshError string
	consecutiveFails int
	lastFaultCode    string
)

func StartBackgroundRefresh(ctx context.Context, interval time.Duration) {
	backgroundRun.Do(func() {
		refreshAndStore()

		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					refreshAndStore()
				}
			}
		}()
	})
}

func refreshAndStore() {
	resp, err := Collect()
	if err != nil {
		cacheMu.Lock()
		lastRefreshError = err.Error()
		consecutiveFails++
		lastFaultCode = classifyReadError(err)
		cacheMu.Unlock()

		log.Printf("ups refresh error: %v", err)
		return
	}

	collectedAt, parseErr := time.Parse(time.RFC3339, resp.CollectedAt)
	if parseErr != nil {
		collectedAt = time.Now()
		resp.CollectedAt = collectedAt.Format(time.RFC3339)
	}

	resp.Stale = false
	resp.LastSuccessAt = collectedAt.Format(time.RFC3339)

	cacheMu.Lock()
	cached = resp
	cacheReady = true
	lastSuccessAt = collectedAt
	lastRefreshError = ""
	consecutiveFails = 0
	lastFaultCode = ""
	cacheMu.Unlock()

	// A switched-off UPS reports zeros: do not pollute the history charts with them.
	if !resp.HasData {
		return
	}

	if err := storeHistorySnapshot(resp.Data, collectedAt); err != nil {
		log.Printf("ups history store error: %v", err)
	}
}

func GetSnapshot() (Response, error) {
	cacheMu.RLock()
	if cacheReady {
		resp := cached
		lastOK := lastSuccessAt
		lastErr := lastRefreshError
		fails := consecutiveFails
		fault := lastFaultCode
		cacheMu.RUnlock()

		if !lastOK.IsZero() {
			resp.LastSuccessAt = lastOK.Format(time.RFC3339)
			resp.Stale = time.Since(lastOK) > staleAfter
			if resp.Stale {
				if lastErr != "" {
					resp.Error = "UPS дані застаріли: " + lastErr
				} else {
					resp.Error = "UPS дані застаріли"
				}
			}
		}

		// Cannot read the UPS right now: say so instead of presenting old numbers as live.
		if fails >= offlineAfterFails || resp.Stale {
			resp.Stale = true
			resp.HasData = false
			resp.Status = faultStatus(fault)
			resp.Error = ""
		}

		return resp, nil
	}

	if consecutiveFails > 0 {
		fault := lastFaultCode
		cacheMu.RUnlock()
		return Response{OK: true, Stale: true, Status: faultStatus(fault)}, nil
	}
	cacheMu.RUnlock()

	resp, err := Collect()
	if err != nil {
		return Response{OK: true, Stale: true, Status: faultStatus(classifyReadError(err))}, nil
	}

	collectedAt, parseErr := time.Parse(time.RFC3339, resp.CollectedAt)
	if parseErr != nil {
		collectedAt = time.Now()
		resp.CollectedAt = collectedAt.Format(time.RFC3339)
	}

	resp.Stale = false
	resp.LastSuccessAt = collectedAt.Format(time.RFC3339)

	cacheMu.Lock()
	cached = resp
	cacheReady = true
	lastSuccessAt = collectedAt
	lastRefreshError = ""
	consecutiveFails = 0
	lastFaultCode = ""
	cacheMu.Unlock()

	if resp.HasData {
		if err := storeHistorySnapshot(resp.Data, collectedAt); err != nil {
			log.Printf("ups history store error: %v", err)
		}
	}

	return resp, nil
}
