package httpapi

import (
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
	registerAuthRoutes(mux, svc)
	mux.Handle("/api/", ownerAuth(svc, cfg, ok))
	mux.Handle("/api/power", powerAuth(svc, cfg, ok))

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
}
