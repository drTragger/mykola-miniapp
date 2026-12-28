package main

import (
	"context"
	"errors"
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
	"github.com/drTragger/mykola-miniapp/internal/push"
	"github.com/drTragger/mykola-miniapp/internal/qbittorrent"
	"github.com/drTragger/mykola-miniapp/internal/store"
	"github.com/drTragger/mykola-miniapp/internal/system"
	"github.com/drTragger/mykola-miniapp/internal/telegram"
	"github.com/drTragger/mykola-miniapp/internal/ups"
)

func main() {
	authDB, err := store.Open(store.DefaultPath)
	if err != nil {
		log.Fatal("open auth db: ", err)
	}
	defer authDB.Close()

	if len(os.Args) > 1 {
		if os.Args[1] == "hook-token" {
			token, err := auth.HookToken(authDB)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println(token)
			return
		}
		if os.Args[1] != "setup-code" {
			log.Fatalf("unknown command %q (available: setup-code, hook-token)", os.Args[1])
		}
		code, err := auth.NewSetupCode(authDB)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Код для додавання пристрою (діє %d хв, одноразовий): %s\n", int(auth.SetupCodeTTL.Minutes()), code)
		return
	}

	cfg := config.Load()

	authSvc, err := auth.New(authDB, cfg.Auth.Origin)
	if err != nil {
		log.Fatal("init auth: ", err)
	}
	hookToken, err := auth.HookToken(authDB)
	if err != nil {
		log.Fatal("init hooks: ", err)
	}
	pushSvc, err := push.New(authDB, cfg.Push.Subject)
	if err != nil {
		log.Fatal("init push: ", err)
	}

	if err := metrics.InitHistory(); err != nil {
		log.Fatal(err)
	}

	if err := ups.InitHistory(); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	metrics.StartBackgroundRefresh(ctx, 5*time.Second)
	ups.StartBackgroundRefresh(ctx, 10*time.Second)
	system.StartBackgroundRefresh(ctx, 15*time.Second)

	go runTelegramBot(ctx, cfg)

	qbClient, err := qbittorrent.NewClient(cfg)
	if err != nil {
		log.Fatal(err)
	}
	go pushSvc.WatchDownloads(ctx, qbClient, cfg.QBittorrent.ManagedCategories)

	handler, err := httpapi.NewRouter(cfg, authSvc, pushSvc, hookToken)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              cfg.App.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Println("Mini App server started on", cfg.App.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down HTTP server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	log.Println("Shutdown complete")
}

func runTelegramBot(ctx context.Context, cfg config.Config) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("telegram bot panic recovered: %v", r)
		}
	}()

	telegram.StartBot(ctx, cfg)
}
