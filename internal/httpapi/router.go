package httpapi

import (
	"context"
	"io"
	"io/fs"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/push"
	"github.com/drTragger/mykola-miniapp/internal/web"
)

func NewRouter(cfg config.Config, authSvc *auth.Service, pushSvc *push.Service, hookToken string) (http.Handler, error) {

	staticFiles, err := web.StaticFS()
	if err != nil {
		return nil, err
	}

	fileServer := http.FileServer(http.FS(staticFiles))

	mux := http.NewServeMux()
	apiMux := http.NewServeMux()

	mux.HandleFunc("/api/health", healthHandler)

	apiMux.HandleFunc("/api/metrics", metricsHandler)
	apiMux.HandleFunc("/api/metrics/history", metricsHistoryHandler)
	apiMux.HandleFunc("/api/ups", upsHandler)
	apiMux.HandleFunc("/api/ups/battery", upsBatteryHandler)
	apiMux.HandleFunc("/api/ups/history", upsHistoryHandler)
	apiMux.HandleFunc("/api/system", systemHandler)
	apiMux.HandleFunc("/api/vpn/summary", vpnSummaryHandler)
	apiMux.HandleFunc("/api/processes", handleProcessesList)
	apiMux.HandleFunc("/api/processes/", handleProcessAction)

	qbHandler, err := newQBittorrentHandler()
	if err != nil {
		return nil, err
	}

	apiMux.HandleFunc("/api/qbittorrent/torrents", qbHandler.list)
	apiMux.HandleFunc("/api/qbittorrent/torrents/pause", qbHandler.pause)
	apiMux.HandleFunc("/api/qbittorrent/torrents/resume", qbHandler.resume)
	apiMux.HandleFunc("/api/qbittorrent/torrents/delete", qbHandler.delete)
	apiMux.HandleFunc("/api/qbittorrent/torrents/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/peers") {
			qbHandler.getTorrentPeers(w, r)
			return
		}

		http.NotFound(w, r)
	})

	mux.Handle("/api/power", powerAuth(authSvc, cfg, http.HandlerFunc(powerHandler)))
	mux.Handle("/api/", ownerAuth(authSvc, cfg, apiMux))
	registerAuthRoutes(mux, authSvc)
	registerPushRoutes(apiMux, pushSvc)
	registerInboxRoutes(apiMux, pushSvc)
	// These may announce an imminent shutdown, so wait for the push to leave the host.
	deliver := func(ctx context.Context, m push.Message) error {
		return pushSvc.BroadcastWait(ctx, m, 4*time.Second)
	}
	mux.Handle("POST /api/hooks/ups", textHook(hookToken, "ups", deliver))
	mux.Handle("POST /api/hooks/system", textHook(hookToken, "system", deliver))
	mux.Handle("POST /api/hooks/{source}", hooksHandler(hookToken, pushSvc.Broadcast))
	mux.Handle("/assets/", fileServer)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")

		if path == "" || path == "index.html" {
			serveIndex(w, staticFiles)
			return
		}

		// Root-level PWA files: sw.js, manifest, icons.
		if info, err := fs.Stat(staticFiles, path); err == nil && !info.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			if strings.HasSuffix(path, ".webmanifest") {
				w.Header().Set("Content-Type", "application/manifest+json")
			}
			fileServer.ServeHTTP(w, r)
			return
		}

		serveIndex(w, staticFiles)
	})

	return recoverMiddleware(logRequests(mux)), nil
}

func serveIndex(w http.ResponseWriter, staticFiles fs.FS) {
	file, err := staticFiles.Open("index.html")
	if err != nil {
		http.Error(w, "index.html not found", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.Copy(w, file)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic in %s %s: %v\n%s", r.Method, r.URL.Path, rec, debug.Stack())
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
