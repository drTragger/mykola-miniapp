package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/descope/virtualwebauthn"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/store"
)

func TestPasskeyFlow(t *testing.T) {
	const origin = "https://app.test"
	db, err := store.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc, err := auth.New(db, origin)
	if err != nil {
		t.Fatal(err)
	}

	var cfg config.Config
	cfg.Telegram.Token = "123:test"
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux := http.NewServeMux()
	a := access{auth: svc, cfg: cfg}
	registerAuthRoutes(mux, svc, a)
	mux.Handle("/api/", a.owner(ok))
	mux.Handle("/api/power", a.fresh(ok))

	var cookie *http.Cookie
	call := func(method, path, body, from string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if from != "" {
			r.Header.Set("Origin", from)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body)
		}
		for _, c := range w.Result().Cookies() {
			cookie = c
		}
		return w.Body.String()
	}

	call("GET", "/api/metrics", "", "", 401)
	call("POST", "/api/auth/register/begin", `{"code":""}`, origin, 401)
	code, err := auth.NewSetupCode(db)
	if err != nil {
		t.Fatal(err)
	}
	call("POST", "/api/auth/register/begin", `{"code":"AAAA"}`, origin, 401)

	rp := virtualwebauthn.RelyingParty{Name: "Mykola Hub", ID: "app.test", Origin: origin}
	device := virtualwebauthn.NewAuthenticator()
	cred := virtualwebauthn.NewCredential(virtualwebauthn.KeyTypeEC2)

	codeBody := `{"code":"` + strings.ToLower(code) + `"}`
	att, err := virtualwebauthn.ParseAttestationOptions(call("POST", "/api/auth/register/begin", codeBody, origin, 200))
	if err != nil {
		t.Fatal(err)
	}
	attResp := virtualwebauthn.CreateAttestationResponse(rp, device, cred, *att)
	call("POST", "/api/auth/register/finish", attResp, origin, 200)
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("weak cookie: %v", cookie)
	}

	call("GET", "/api/metrics", "", "", 204)
	call("POST", "/api/processes/1/action", "", origin, 204)
	call("POST", "/api/processes/1/action", "", "https://jellyfin.test", 403)
	call("POST", "/api/power", "", origin, 204)
	if _, err := db.Exec(`UPDATE sessions SET verified_at = verified_at - 600`); err != nil {
		t.Fatal(err)
	}
	call("POST", "/api/power", "", origin, 403)

	// The setup code and the registration challenge are both single use.
	call("POST", "/api/auth/register/begin", codeBody, origin, 401)
	call("POST", "/api/auth/register/finish", attResp, origin, 401)

	old := cookie
	call("POST", "/api/auth/logout", "", origin, 200)
	cookie = old
	call("GET", "/api/metrics", "", "", 401)
	cookie = nil

	handle := []byte(att.UserID)
	login := func(c virtualwebauthn.Credential, h []byte, from string) string {
		t.Helper()
		opts, err := virtualwebauthn.ParseAssertionOptions(call("POST", "/api/auth/login/begin", "", origin, 200))
		if err != nil {
			t.Fatal(err)
		}
		d := device
		d.Options.UserHandle = h
		party := rp
		party.Origin = from
		return virtualwebauthn.CreateAssertionResponse(party, d, c, *opts)
	}
	call("POST", "/api/auth/login/finish", login(virtualwebauthn.NewCredential(virtualwebauthn.KeyTypeEC2), handle, origin), origin, 401)
	call("POST", "/api/auth/login/finish", login(cred, []byte("someone"), origin), origin, 401)
	call("POST", "/api/auth/login/finish", login(cred, handle, "https://evil.test"), origin, 401)

	resp := login(cred, handle, origin)
	call("POST", "/api/auth/login/finish", resp, origin, 200)
	call("POST", "/api/power", "", origin, 204)
	call("POST", "/api/auth/login/finish", resp, origin, 401)

	// Passkey management: a second passkey can be removed, the last one cannot.
	if _, err := db.Exec(`INSERT INTO credentials (id, data, created_at, name) SELECT 'second', data, created_at, 'iPad' FROM credentials`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO sessions (token_hash, verified_at, expires_at, credential_id)
		VALUES ('a', 0, 1e12, 'second'), ('b', 0, 1e12, 'other')`); err != nil {
		t.Fatal(err)
	}
	var list struct{ Devices []auth.Device }
	if err := json.Unmarshal([]byte(call("GET", "/api/auth/devices", "", "", 200)), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Devices) != 2 || !list.Devices[0].Current || list.Devices[1].Current || list.Devices[0].LastUsedAt == 0 {
		t.Fatalf("devices: %+v", list.Devices)
	}
	sessions := func(want int) {
		t.Helper()
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&n); err != nil || n != want {
			t.Fatalf("%d sessions, want %d (%v)", n, want, err)
		}
	}
	sessions(3)
	call("DELETE", "/api/auth/devices/unknown", "", origin, 404)
	call("DELETE", "/api/auth/devices/second", "", "https://evil.test", 403)
	call("DELETE", "/api/auth/devices/second", "", origin, 200)
	sessions(2)
	call("DELETE", "/api/auth/devices/"+list.Devices[0].ID, "", origin, 409)
	call("POST", "/api/auth/logout-others", "", origin, 200)
	sessions(1)
	call("GET", "/api/metrics", "", "", 204)
	if _, err := db.Exec(`UPDATE sessions SET verified_at = verified_at - 600`); err != nil {
		t.Fatal(err)
	}
	if body := call("POST", "/api/auth/logout-others", "", origin, 403); !strings.Contains(body, codePasskeyRequired) {
		t.Fatalf("the page needs the code to ask for Face ID: %s", body)
	}

	cookie = nil
	for range authRateLimit {
		r := httptest.NewRequest("POST", "/api/auth/login/begin", nil)
		mux.ServeHTTP(httptest.NewRecorder(), r)
	}
	call("POST", "/api/auth/login/begin", "", origin, 429)
}
