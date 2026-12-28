// Package httpapi serves the page and its JSON API.
package httpapi

import (
	"context"
	"io/fs"
	"net/http"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/metrics"
	"github.com/drTragger/mykola-miniapp/internal/processes"
	"github.com/drTragger/mykola-miniapp/internal/push"
	"github.com/drTragger/mykola-miniapp/internal/system"
	"github.com/drTragger/mykola-miniapp/internal/ups"
)

type Deps struct {
	Config    config.Config
	Auth      *auth.Service
	Push      *push.Service
	Metrics   *metrics.Service
	System    *system.Service
	UPS       *ups.Service
	Processes *processes.Service
	Torrents  TorrentClient
	HookToken string
	Files     fs.FS // the built page
}

func NewRouter(d Deps) (http.Handler, error) {
	static, err := staticHandler(d.Files)
	if err != nil {
		return nil, err
	}
	a := access{auth: d.Auth, cfg: d.Config}

	mux := http.NewServeMux()
	mux.Handle("GET /", static)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) { writeOK(w) })
	registerAuthRoutes(mux, d.Auth, a)

	owner := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, a.owner(h)) }
	owner("GET /api/metrics", snapshot(d.Metrics.Snapshot))
	owner("GET /api/metrics/history", historyHandler(d.Metrics.History))
	owner("GET /api/ups", snapshot(d.UPS.Snapshot))
	owner("GET /api/ups/battery", snapshot(d.UPS.Battery))
	owner("GET /api/ups/history", historyHandler(d.UPS.History))
	owner("GET /api/system", snapshot(d.System.Snapshot))
	owner("GET /api/vpn/summary", snapshot(d.System.VPNSummary))
	owner("GET /api/processes", listProcesses(d.Processes))
	owner("GET /api/qbittorrent/torrents", listTorrents(d.Torrents))
	owner("GET /api/qbittorrent/torrents/{hash}/peers", listPeers(d.Torrents))
	owner("POST /api/qbittorrent/torrents/pause", torrentsAction(func(ctx context.Context, req torrentsRequest) error {
		return d.Torrents.Pause(ctx, req.Hashes)
	}))
	owner("POST /api/qbittorrent/torrents/resume", torrentsAction(func(ctx context.Context, req torrentsRequest) error {
		return d.Torrents.Resume(ctx, req.Hashes)
	}))
	registerPushRoutes(owner, d.Push)
	registerInboxRoutes(owner, d.Push)

	mux.Handle("POST /api/power", a.fresh(powerHandler))
	mux.Handle("POST /api/processes/{pid}/action", a.fresh(signalProcess(d.Processes)))
	mux.Handle("POST /api/qbittorrent/torrents/delete", a.fresh(torrentsAction(func(ctx context.Context, req torrentsRequest) error {
		return d.Torrents.Delete(ctx, req.Hashes, req.DeleteFiles)
	})))

	// These may announce an imminent shutdown, so wait for the push to leave the host.
	deliver := func(ctx context.Context, m push.Message) error {
		return d.Push.BroadcastWait(ctx, m, 4*time.Second)
	}
	mux.Handle("POST /api/hooks/ups", textHook(d.HookToken, "ups", deliver))
	mux.Handle("POST /api/hooks/system", textHook(d.HookToken, "system", deliver))
	mux.Handle("POST /api/hooks/{source}", hooksHandler(d.HookToken, d.Push.Broadcast))

	return recoverPanics(logRequests(securityHeaders(mux))), nil
}
