package httpapi

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/power"
	"github.com/drTragger/mykola-miniapp/internal/store"
)

const testOrigin = "https://app.test"

func testAccess(t *testing.T) (access, *sql.DB) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc, err := auth.New(db, testOrigin)
	if err != nil {
		t.Fatal(err)
	}
	var cfg config.Config
	cfg.Debug.AllowDevBypass = true // must NOT matter for the power endpoint
	return access{auth: svc, cfg: cfg}, db
}

// signIn creates a session confirmed with a passkey some time ago and returns its request headers.
func signIn(t *testing.T, db *sql.DB, age time.Duration) map[string]string {
	t.Helper()
	token := t.Name() + age.String()
	sum := sha256.Sum256([]byte(token))
	now := time.Now()
	if _, err := db.Exec(`INSERT INTO sessions (token_hash, verified_at, expires_at) VALUES (?, ?, ?)`,
		hex.EncodeToString(sum[:]), now.Add(-age).Unix(), now.Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"Origin": testOrigin, "Cookie": auth.CookieName + "=" + token}
}

func doPower(h http.Handler, method, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/power", strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:1234"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPowerEndpoint(t *testing.T) {
	powerDelay = 0
	called := make(chan power.Action, 4)
	orig := power.Run
	power.Run = func(a power.Action) error { called <- a; return nil }
	defer func() { power.Run = orig }()

	a, db := testAccess(t)
	h := a.fresh(powerHandler)
	good := signIn(t, db, 0)

	cases := []struct {
		name    string
		method  string
		body    string
		headers map[string]string
		status  int
		expect  power.Action
	}{
		{"no auth", "POST", `{"action":"reboot"}`, nil, 401, ""},
		{"dev bypass ignored", "POST", `{"action":"reboot"}`, map[string]string{"X-Debug-Dev-Access": "1"}, 401, ""},
		{"unknown session", "POST", `{"action":"reboot"}`, map[string]string{"Origin": testOrigin, "Cookie": auth.CookieName + "=nope"}, 401, ""},
		{"another site", "POST", `{"action":"reboot"}`, map[string]string{"Origin": "https://evil.test", "Cookie": good["Cookie"]}, 403, ""},
		{"old passkey check", "POST", `{"action":"reboot"}`, signIn(t, db, time.Hour), 403, ""},
		{"unknown action", "POST", `{"action":"halt; rm -rf /"}`, good, 400, ""},
		{"bad body", "POST", `nope`, good, 400, ""},
		{"reboot ok", "POST", `{"action":"reboot"}`, good, 200, power.Reboot},
		{"poweroff ok", "POST", `{"action":"poweroff"}`, good, 200, power.Poweroff},
	}

	for _, tc := range cases {
		rec := doPower(h, tc.method, tc.body, tc.headers)
		if rec.Code != tc.status {
			t.Errorf("%s: status %d, want %d (%s)", tc.name, rec.Code, tc.status, rec.Body.String())
			continue
		}
		if tc.expect == "" {
			select {
			case a := <-called:
				t.Errorf("%s: power action %q must not run", tc.name, a)
			case <-time.After(50 * time.Millisecond):
			}
			continue
		}
		select {
		case a := <-called:
			if a != tc.expect {
				t.Errorf("%s: ran %q, want %q", tc.name, a, tc.expect)
			}
		case <-time.After(time.Second):
			t.Errorf("%s: power action %q did not run", tc.name, tc.expect)
		}
	}
}

func TestOwnerAndDevAccess(t *testing.T) {
	a, db := testAccess(t)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	dev := map[string]string{"X-Debug-Dev-Access": "1"}
	tunnel := map[string]string{"X-Debug-Dev-Access": "1", "CF-Connecting-IP": "8.8.8.8"}

	check := func(name string, a access, headers map[string]string, want int) {
		t.Helper()
		if got := doPower(a.owner(ok), "GET", "", headers).Code; got != want {
			t.Errorf("%s: %d, want %d", name, got, want)
		}
	}
	check("owner", a, signIn(t, db, 0), 204)
	check("owner without a fresh passkey check", a, signIn(t, db, time.Hour), 204)
	check("stranger", a, nil, 401)
	check("local dev", a, dev, 204)
	check("dev header through the tunnel", a, tunnel, 401)

	noDev := a
	noDev.cfg.Debug.AllowDevBypass = false
	check("dev access off", noDev, dev, 401)
}

func TestRemoteDevRequest(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Debug-Dev-Access", "1")
	r.Header.Set("CF-Connecting-IP", "127.0.0.1")
	r.RemoteAddr = "192.168.1.5:999"
	if isDevRequest(r) || clientIP(r) != "192.168.1.5" {
		t.Error("a LAN client must not pass for a local one")
	}
}
