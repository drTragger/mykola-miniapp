package push

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/drTragger/mykola-miniapp/internal/qbittorrent"
	"github.com/drTragger/mykola-miniapp/internal/store"
)

type fakeLister []qbittorrent.Torrent

func (f fakeLister) ListTorrents(context.Context) ([]qbittorrent.Torrent, error) { return f, nil }

func TestDownloadNotifications(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	status := make(chan int, 10)
	hits := make(chan struct{}, 10)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(<-status)
		hits <- struct{}{}
	}))
	defer srv.Close()

	svc, err := New(db, "admin@example.com")
	if err != nil {
		t.Fatal(err)
	}
	svc.client = srv.Client()
	svc.retries = []time.Duration{time.Millisecond}
	again, err := New(db, "admin@example.com")
	if err != nil || again.PublicKey() != svc.PublicKey() {
		t.Fatal("VAPID key must survive restarts")
	}

	key, _ := ecdh.P256().GenerateKey(rand.Reader)
	enc := base64.RawURLEncoding.EncodeToString
	if err := svc.Subscribe(webpush.Subscription{Endpoint: srv.URL, Keys: webpush.Keys{
		P256dh: enc(key.PublicKey().Bytes()), Auth: enc(make([]byte, 16)),
	}}); err != nil {
		t.Fatal(err)
	}

	expect := func(name string, want int, list fakeLister) {
		t.Helper()
		if err := svc.checkDownloads(context.Background(), list, []string{"films"}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond) // the first attempt runs in the background
		if err := svc.retryDue(context.Background()); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < want; i++ {
			select {
			case <-hits:
			case <-time.After(3 * time.Second):
				t.Fatalf("%s: missing push %d", name, i+1)
			}
		}
		select {
		case <-hits:
			t.Fatalf("%s: unexpected push", name)
		case <-time.After(100 * time.Millisecond):
		}
	}

	now := time.Now().Unix()
	old := qbittorrent.Torrent{Hash: "a", Progress: 1, CompletedOn: now - 60}
	active := qbittorrent.Torrent{Hash: "b", Progress: 0.5, CompletedOn: -1}
	done := qbittorrent.Torrent{Hash: "b", Progress: 1, CompletedOn: now}
	stale := qbittorrent.Torrent{Hash: "c", Progress: 1, CompletedOn: now - 3*86400}

	expect("first run", 0, fakeLister{old, active})
	status <- 500 // temporary failure is retried
	status <- 201
	expect("finished", 2, fakeLister{old, done})
	expect("repeat", 0, fakeLister{old, done})
	expect("empty list", 0, nil)
	expect("back after empty list", 0, fakeLister{old, done, stale})

	expect("managed by radarr", 0, fakeLister{{Hash: "e", Progress: 1, CompletedOn: now, Category: "films"}})

	status <- 201
	if err := svc.BroadcastWait(context.Background(), Message{Title: "ups"}, 3*time.Second); err != nil {
		t.Fatal(err)
	}
	select {
	case <-hits:
	default:
		t.Fatal("BroadcastWait returned before delivery")
	}
	start := time.Now() // the push service hangs: the caller must still get control back
	_ = svc.BroadcastWait(context.Background(), Message{Title: "ups"}, 50*time.Millisecond)
	if time.Since(start) > time.Second {
		t.Fatal("BroadcastWait ignored its timeout")
	}
	status <- 201
	<-hits

	status <- 410
	expect("gone", 1, fakeLister{{Hash: "d", Progress: 1, CompletedOn: now}})
	time.Sleep(50 * time.Millisecond)
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM push_subscriptions`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("expired subscription kept: %d %v", n, err)
	}

	// Two announced downloads and two direct messages, recorded once each regardless of retries.
	items, _, err := svc.Notifications(0, 100)
	if err != nil || len(items) != 4 || items[0].ID < items[1].ID {
		t.Fatalf("inbox: %v %v", items, err)
	}
	page, more, err := svc.Notifications(0, 3)
	if err != nil || len(page) != 3 || !more {
		t.Fatalf("first page: %v %v %v", page, more, err)
	}
	page, more, err = svc.Notifications(page[2].ID, 3)
	if err != nil || len(page) != 1 || more || page[0].ID != items[3].ID {
		t.Fatalf("last page: %v %v %v", page, more, err)
	}
	if n, latest, err := svc.Unread(items[2].ID); err != nil || n != 2 || latest != items[0].ID {
		t.Fatalf("unread: %d %d %v", n, latest, err)
	}
	if err := svc.ClearNotifications(items[1].ID); err != nil {
		t.Fatal(err)
	}
	if left, _, _ := svc.Notifications(0, 100); len(left) != 1 || left[0].ID != items[0].ID {
		t.Fatalf("clear must keep newer entries: %v", left)
	}
	if err := svc.DeleteNotification(items[0].ID); err != nil {
		t.Fatal(err)
	}
	if left, _, _ := svc.Notifications(0, 100); len(left) != 0 {
		t.Fatalf("delete: %v", left)
	}
}

// A message that could not be sent before a restart is sent after it.
func TestOutboxSurvivesRestart(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	online := false
	delivered := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !online {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		delivered++
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	start := func() *Service {
		svc, err := New(db, "admin@example.com")
		if err != nil {
			t.Fatal(err)
		}
		svc.client = srv.Client()
		svc.retries = []time.Duration{time.Millisecond, time.Millisecond}
		return svc
	}

	svc := start()
	key, _ := ecdh.P256().GenerateKey(rand.Reader)
	enc := base64.RawURLEncoding.EncodeToString
	if err := svc.Subscribe(webpush.Subscription{Endpoint: srv.URL, Keys: webpush.Keys{
		P256dh: enc(key.PublicKey().Bytes()), Auth: enc(make([]byte, 16)),
	}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := svc.BroadcastWait(ctx, Message{Title: "power lost"}, 3*time.Second); err != nil {
		t.Fatal(err)
	}

	online = true
	time.Sleep(5 * time.Millisecond)
	svc = start()
	for range 2 {
		if err := svc.retryDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if delivered != 1 {
		t.Fatalf("delivered %d times, want once", delivered)
	}

	online = false // gives up after the last retry
	if err := svc.BroadcastWait(ctx, Message{Title: "x"}, 3*time.Second); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		time.Sleep(3 * time.Millisecond)
		_ = svc.retryDue(ctx)
	}
	var left int
	if err := db.QueryRow(`SELECT COUNT(*) FROM push_outbox`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d messages stuck in the outbox, %v", left, err)
	}
}
