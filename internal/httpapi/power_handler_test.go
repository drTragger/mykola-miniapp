package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/power"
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

func newPowerTestHandler() http.Handler {
	var cfg config.Config
	cfg.Telegram.Token = testToken
	cfg.Telegram.AdminIDs = []int64{42}
	cfg.Debug.AllowDevBypass = true // must NOT matter for power endpoint
	return strictAdminAuth(cfg, http.HandlerFunc(powerHandler))
}

func doPower(h http.Handler, method, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/power", strings.NewReader(body))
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

	h := newPowerTestHandler()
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
		{"wrong method", "GET", ``, good, 405, ""},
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
