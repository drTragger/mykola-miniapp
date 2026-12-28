package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/httpapi"
	"github.com/drTragger/mykola-miniapp/internal/metrics"
	"github.com/drTragger/mykola-miniapp/internal/processes"
	"github.com/drTragger/mykola-miniapp/internal/push"
	"github.com/drTragger/mykola-miniapp/internal/qbittorrent"
	"github.com/drTragger/mykola-miniapp/internal/store"
	"github.com/drTragger/mykola-miniapp/internal/system"
	"github.com/drTragger/mykola-miniapp/internal/telegram"
	"github.com/drTragger/mykola-miniapp/internal/ups"
	"github.com/drTragger/mykola-miniapp/internal/web"
)

const (
	configPath      = "config.toml"
	shutdownTimeout = 10 * time.Second
)

func main() {
	log.SetFlags(0) // journald adds the time
	var err error
	if len(os.Args) > 1 {
		err = runCommand(os.Args[1])
	} else {
		err = serve()
	}
	if err != nil {
		log.Fatal(err)
	}
}

func runCommand(name string) error {
	db, err := store.Open(store.DefaultPath)
	if err != nil {
		return fmt.Errorf("open auth db: %w", err)
	}
	defer db.Close()

	switch name {
	case "setup-code":
		code, err := auth.NewSetupCode(db)
		if err != nil {
			return err
		}
		fmt.Printf("Код для додавання пристрою (діє %d хв, одноразовий): %s\n", int(auth.SetupCodeTTL.Minutes()), code)
	case "hook-token":
		token, err := auth.HookToken(db)
		if err != nil {
			return err
		}
		fmt.Println(token)
	default:
		return fmt.Errorf("unknown command %q (available: setup-code, hook-token)", name)
	}
	return nil
}

func serve() error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	db, err := store.Open(store.DefaultPath)
	if err != nil {
		return fmt.Errorf("open auth db: %w", err)
	}
	defer db.Close()

	authSvc, err := auth.New(db, cfg.Auth.Origin)
	if err != nil {
		return fmt.Errorf("init auth: %w", err)
	}
	hookToken, err := auth.HookToken(db)
	if err != nil {
		return fmt.Errorf("init hooks: %w", err)
	}
	pushSvc, err := push.New(db, cfg.Push.Subject)
	if err != nil {
		return fmt.Errorf("init push: %w", err)
	}
	metricsSvc, err := metrics.New(metrics.HistoryPath)
	if err != nil {
		return err
	}
	upsSvc, err := ups.New(ups.HistoryPath)
	if err != nil {
		return err
	}
	torrents, err := qbittorrent.NewClient(cfg.QBittorrent.BaseURL, cfg.QBittorrent.Username, cfg.QBittorrent.Password)
	if err != nil {
		return err
	}
	systemSvc := system.New(torrents, metricsSvc.Network)
	files, err := web.StaticFS()
	if err != nil {
		return err
	}
	handler, err := httpapi.NewRouter(httpapi.Deps{
		Config: cfg, Auth: authSvc, Push: pushSvc, Metrics: metricsSvc, System: systemSvc, UPS: upsSvc,
		Processes: processes.New(), Torrents: torrents, HookToken: hookToken, Files: files,
	})
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go metricsSvc.Run(ctx)
	go upsSvc.Run(ctx)
	go systemSvc.Run(ctx)
	go pushSvc.Run(ctx)
	go pushSvc.WatchDownloads(ctx, torrents, cfg.QBittorrent.ManagedCategories)
	go runTelegramBot(ctx, cfg)

	server := &http.Server{
		Addr:              cfg.App.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	log.Println("listening on", cfg.App.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Println("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func runTelegramBot(ctx context.Context, cfg config.Config) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("telegram bot panic recovered: %v", r)
		}
	}()

	telegram.StartBot(ctx, cfg)
}
