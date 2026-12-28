package push

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/qbittorrent"
	"github.com/drTragger/mykola-miniapp/internal/store"
)

const (
	downloadPollInterval = 20 * time.Second
	// Older completions are recorded silently, so a long outage does not cause a flood.
	maxDownloadAge = 24 * time.Hour
)

type TorrentLister interface {
	ListTorrents(ctx context.Context) ([]qbittorrent.Torrent, error)
}

// WatchDownloads notifies once per finished torrent. Seen completions are stored,
// so downloads that finish while the service restarts are still reported.
// Torrents in the managed categories are recorded but not announced.
func (s *Service) WatchDownloads(ctx context.Context, lister TorrentLister, managed []string) {
	ticker := time.NewTicker(downloadPollInterval)
	defer ticker.Stop()

	failing := false
	for {
		err := s.checkDownloads(ctx, lister, managed)
		if err != nil && !failing {
			log.Printf("download watcher: %v", err)
		} else if err == nil && failing {
			log.Println("download watcher: recovered")
		}
		failing = err != nil

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) checkDownloads(ctx context.Context, lister TorrentLister, managed []string) error {
	torrents, err := lister.ListTorrents(ctx)
	if err != nil {
		return err
	}

	// First run: everything already finished is old news.
	startedAt, err := store.GetKV(s.db, "downloads_seeded")
	if err != nil {
		return err
	}

	for _, t := range torrents {
		if t.Progress < 1 || t.CompletedOn <= 0 {
			continue
		}
		res, err := s.db.Exec(`INSERT OR IGNORE INTO seen_downloads (hash, completed_on) VALUES (?, ?)`,
			t.Hash, t.CompletedOn)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 || startedAt == "" || slices.Contains(managed, t.Category) ||
			time.Since(time.Unix(t.CompletedOn, 0)) > maxDownloadAge {
			continue
		}
		if err := s.Broadcast(ctx, Message{
			Title: "✅ Завантажено", Body: t.Name, URL: "/?tab=qbittorrent", Tag: "download-" + t.Hash,
			Source: "qbittorrent", Level: LevelSuccess,
		}); err != nil {
			return err
		}
	}

	if startedAt == "" {
		return store.SetKV(s.db, "downloads_seeded", "1")
	}
	return nil
}
