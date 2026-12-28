package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/power"
	"github.com/drTragger/mykola-miniapp/internal/store"
)

const testToken = "123:test-token"

func signedInitData(userID int64, authDate time.Time) string {
	v := url.Values{}
	v.Set("auth_date", strconv.FormatInt(authDate.Unix(), 10))
	v.Set("user", `{"id":`+strconv.FormatInt(userID, 10)+`}`)

	parts := []string{}
	for k, vals := range v {
		parts = append(parts, k+"="+vals[0])
	}
	sort.Strings(parts)

	outer := hmac.New(sha256.New, []byte("WebAppData"))
	outer.Write([]byte(testToken))
	mac := hmac.New(sha256.New, outer.Sum(nil))
	mac.Write([]byte(strings.Join(parts, "\n")))
	v.Set("hash", hex.EncodeToString(mac.Sum(nil)))
	return v.Encode()
}

func testAccess(t *testing.T) access {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc, err := auth.New(db, "https://app.test")
	if err != nil {
		t.Fatal(err)
	}
	var cfg config.Config
	cfg.Telegram.Token = testToken
	cfg.Telegram.AdminIDs = []int64{42}
	cfg.Debug.AllowDevBypass = true // must NOT matter for the power endpoint
	return access{auth: svc, cfg: cfg}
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

	h := testAccess(t).fresh(powerHandler)
	good := map[string]string{"X-Telegram-Init-Data": signedInitData(42, time.Now())}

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
		{"bad hash", "POST", `{"action":"reboot"}`, map[string]string{"X-Telegram-Init-Data": "auth_date=1&user=%7B%22id%22%3A42%7D&hash=00"}, 401, ""},
		{"non-admin", "POST", `{"action":"reboot"}`, map[string]string{"X-Telegram-Init-Data": signedInitData(7, time.Now())}, 403, ""},
		{"stale init data", "POST", `{"action":"reboot"}`, map[string]string{"X-Telegram-Init-Data": signedInitData(42, time.Now().Add(-48*time.Hour))}, 401, ""},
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

func TestTelegramAndDevAccess(t *testing.T) {
	a := testAccess(t)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	initData := func(id int64, age time.Duration) map[string]string {
		return map[string]string{"X-Telegram-Init-Data": signedInitData(id, time.Now().Add(-age))}
	}
	dev := map[string]string{"X-Debug-Dev-Access": "1"}
	tunnel := map[string]string{"X-Debug-Dev-Access": "1", "CF-Connecting-IP": "8.8.8.8"}

	check := func(name string, a access, headers map[string]string, want int) {
		t.Helper()
		if got := doPower(a.owner(ok), "GET", "", headers).Code; got != want {
			t.Errorf("%s: %d, want %d", name, got, want)
		}
	}
	check("owner", a, initData(42, 0), 204)
	check("old init data", a, initData(42, 48*time.Hour), 401)
	check("stranger", a, initData(7, 0), 403)
	check("local dev", a, dev, 204)
	check("dev header through the tunnel", a, tunnel, 401)

	noAdmins := a
	noAdmins.cfg.Telegram.AdminIDs = nil
	check("empty admin list lets nobody in", noAdmins, initData(42, 0), 403)
	noDev := a
	noDev.cfg.Debug.AllowDevBypass = false
	check("dev access off", noDev, dev, 401)

	if _, ok := validateTelegramInitData(signedInitData(42, time.Now()), ""); ok {
		t.Error("init data accepted without a bot token")
	}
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
