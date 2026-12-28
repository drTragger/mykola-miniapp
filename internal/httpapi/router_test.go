package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/metrics"
	"github.com/drTragger/mykola-miniapp/internal/processes"
	"github.com/drTragger/mykola-miniapp/internal/push"
	"github.com/drTragger/mykola-miniapp/internal/qbittorrent"
	"github.com/drTragger/mykola-miniapp/internal/system"
	"github.com/drTragger/mykola-miniapp/internal/ups"
)

type fakeTorrents struct{ calls []string }

func (f *fakeTorrents) ListTorrents(context.Context) ([]qbittorrent.Torrent, error) {
	return []qbittorrent.Torrent{{Name: "x"}}, nil
}
func (f *fakeTorrents) Peers(context.Context, string) ([]qbittorrent.Peer, error) { return nil, nil }
func (f *fakeTorrents) Pause(context.Context, []string) error {
	f.calls = append(f.calls, "pause")
	return nil
}
func (f *fakeTorrents) Resume(context.Context, []string) error {
	f.calls = append(f.calls, "resume")
	return nil
}
func (f *fakeTorrents) Delete(context.Context, []string, bool) error {
	f.calls = append(f.calls, "delete")
	return nil
}
func (f *fakeTorrents) Preferences(context.Context) (qbittorrent.Preferences, error) {
	return qbittorrent.Preferences{Interface: "wg0"}, nil
}

func TestRouter(t *testing.T) {
	dir := t.TempDir()
	a := testAccess(t)
	metricsSvc, err := metrics.New(filepath.Join(dir, "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	upsSvc, err := ups.New(filepath.Join(dir, "u.db"))
	if err != nil {
		t.Fatal(err)
	}
	torrents := &fakeTorrents{}
	h, err := NewRouter(Deps{
		Config: a.cfg, Auth: a.auth, Push: &push.Service{}, Metrics: metricsSvc, UPS: upsSvc,
		System: system.New(torrents, metricsSvc.Network), Processes: processes.New(), Torrents: torrents, HookToken: "hook",
		Files: fstest.MapFS{
			"index.html": {Data: []byte("<html>page")}, "sw.js": {Data: []byte("sw")},
			"assets/app-1a2b.js": {Data: []byte("js")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	owner := map[string]string{"X-Telegram-Init-Data": signedInitData(42, time.Now())}
	call := func(method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	hash := strings.Repeat("a", 40)
	for _, tc := range []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"GET", "/api/metrics", "", 200, `"ramTotalBytes"`},
		{"GET", "/api/metrics/history?limit=99999999999", "", 200, `"points"`},
		{"GET", "/api/ups", "", 200, `"hasData":false`},
		{"GET", "/api/ups/battery", "", 200, `"batteryPercent":null`},
		{"GET", "/api/ups/history", "", 200, `"points":[]`},
		{"GET", "/api/system", "", 200, `"binding":"wg0"`},
		{"GET", "/api/vpn/summary", "", 200, `"vpnOk"`},
		{"GET", "/api/processes?limit=1", "", 200, `"total"`},
		{"GET", "/api/qbittorrent/torrents", "", 200, `"name":"x"`},
		{"GET", "/api/qbittorrent/torrents/all/peers", "", 400, ""},
		{"GET", "/api/qbittorrent/torrents/" + hash + "/peers", "", 200, ""},
		{"POST", "/api/qbittorrent/torrents/pause", `{"hashes":["` + hash + `"]}`, 200, ""},
		{"POST", "/api/qbittorrent/torrents/delete", `{"hashes":["all"],"deleteFiles":true}`, 400, "invalid hash"},
		{"POST", "/api/qbittorrent/torrents/delete", `{"hashes":[]}`, 400, ""},
		{"POST", "/api/qbittorrent/torrents/delete", `{"hashes":["` + hash + `"]}`, 200, ""},
		{"POST", "/api/qbittorrent/torrents/pause", `{"hashes":["` + strings.Repeat("x", maxJSONBody) + `"]}`, 400, "invalid body"},
		{"POST", "/api/processes/1/action", `{"action":"kill"}`, 409, ""},
		{"POST", "/api/processes/x/action", `{}`, 400, ""},
		{"POST", "/api/metrics", "", 405, ""},
		{"GET", "/api/nope", "", 404, ""},
	} {
		w := call(tc.method, tc.path, tc.body, owner)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s %s: %d %.200s, want %d %s", tc.method, tc.path, w.Code, w.Body, tc.status, tc.contains)
		}
		if tc.status < 400 {
			if got := call(tc.method, tc.path, tc.body, nil).Code; got != 401 {
				t.Errorf("%s %s without signing in: %d", tc.method, tc.path, got)
			}
		}
	}
	if got := strings.Join(torrents.calls, ","); got != "pause,delete" {
		t.Errorf("torrent calls: %s", got)
	}

	for path, want := range map[string]struct {
		status      int
		cache, body string
	}{
		"/":                   {200, "no-cache", "page"},
		"/index.html":         {200, "no-cache", "page"},
		"/some/page":          {200, "no-cache", "page"},
		"/sw.js":              {200, "no-cache", "sw"},
		"/assets/app-1a2b.js": {200, "public, max-age=31536000, immutable", "js"},
		"/assets/":            {404, "", ""},
		"/assets/old.js":      {404, "", ""},
	} {
		w := call("GET", path, "", nil)
		if w.Code != want.status || w.Header().Get("Cache-Control") != want.cache || !strings.Contains(w.Body.String(), want.body) {
			t.Errorf("%s: %d %q %.80s", path, w.Code, w.Header().Get("Cache-Control"), w.Body)
		}
		for _, name := range []string{"Content-Security-Policy", "Strict-Transport-Security", "X-Content-Type-Options"} {
			if w.Header().Get(name) == "" {
				t.Errorf("%s: no %s", path, name)
			}
		}
	}
}

func TestRecoverPanics(t *testing.T) {
	w := httptest.NewRecorder()
	recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })).
		ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 {
		t.Errorf("status %d", w.Code)
	}
}

func TestRateLimiter(t *testing.T) {
	l := newRateLimiter(2, time.Minute)
	now := time.Now()
	for i, want := range []bool{true, true, false} {
		if got := l.allow("a", now); got != want {
			t.Errorf("request %d: %v", i, got)
		}
	}
	if !l.allow("b", now) || !l.allow("a", now.Add(time.Minute)) {
		t.Error("other clients and the next minute must pass")
	}
}
