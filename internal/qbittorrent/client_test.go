package qbittorrent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient(t *testing.T) {
	const hash = "0123456789012345678901234567890123456789"
	logins, stopped := 0, ""
	session := "one"
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("password") != "secret" {
			_, _ = w.Write([]byte("Fails."))
			return
		}
		logins++
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: session, Path: "/"})
		_, _ = w.Write([]byte("Ok."))
	})
	guard := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if c, err := r.Cookie("SID"); err != nil || c.Value != session {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
	mux.HandleFunc("GET /api/v2/torrents/info", guard(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"hash":"` + hash + `","dlspeed":7,"completion_on":9,"total_size":11}]`))
	}))
	mux.HandleFunc("GET /api/v2/sync/torrentPeers", guard(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"peers":{"1.2.3.4:5":{"ip":"1.2.3.4","port":5,"dl_speed":3}}}`))
	}))
	// Version 5: there is no "pause" any more.
	mux.HandleFunc("POST /api/v2/torrents/stop", guard(func(_ http.ResponseWriter, r *http.Request) {
		stopped = r.FormValue("hashes")
	}))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx := context.Background()
	c, err := NewClient(srv.URL+"/", "u", "secret")
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		list, err := c.ListTorrents(ctx)
		if err != nil || len(list) != 1 || list[0].DlSpeed != 7 || list[0].CompletedOn != 9 || list[0].TotalSize != 11 {
			t.Fatalf("list: %+v %v", list, err)
		}
	}
	if logins != 1 {
		t.Errorf("logged in %d times, want once", logins)
	}
	session = "two" // qBittorrent restarted
	if peers, err := c.Peers(ctx, hash); err != nil || len(peers) != 1 || peers[0].DLRate != 3 {
		t.Fatalf("peers: %+v %v", peers, err)
	}
	if err := c.Pause(ctx, []string{hash, "b"}); err != nil || stopped != hash+"|b" {
		t.Fatalf("pause: %q %v", stopped, err)
	}
	if logins != 2 {
		t.Errorf("logged in %d times, want 2", logins)
	}

	wrong, _ := NewClient(srv.URL, "u", "nope")
	if _, err := wrong.ListTorrents(ctx); err == nil {
		t.Error("wrong password must fail")
	}
}
