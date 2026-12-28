package httpapi

import (
	"net"
	"net/http"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
)

const (
	// Actions that are hard to undo need a passkey check this recent.
	freshPasskeyMaxAge = 5 * time.Minute

	codePasskeyRequired = "passkey_required"
)

// access lets only the owner's passkey session call the API.
type access struct {
	auth *auth.Service
	cfg  config.Config
}

// owner guards everything that shows data or can be undone.
func (a access) owner(next http.Handler) http.Handler { return a.guard(next, false) }

// fresh guards power, killing processes, deleting torrents and managing passkeys.
func (a access) fresh(next http.HandlerFunc) http.Handler { return a.guard(next, true) }

func (a access) guard(next http.Handler, needFresh bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verifiedAt, ok := a.auth.Session(r)
		switch {
		case !ok:
			if !needFresh && a.cfg.Debug.AllowDevBypass && isDevRequest(r) {
				next.ServeHTTP(w, r)
				return
			}
			writeError(w, http.StatusUnauthorized, "Потрібно увійти")
			return
		case !a.auth.SameOrigin(r):
			writeError(w, http.StatusForbidden, "bad origin")
			return
		case needFresh && time.Since(verifiedAt) > freshPasskeyMaxAge:
			writeJSON(w, http.StatusForbidden, apiError{"Потрібне підтвердження Face ID", codePasskeyRequired})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isDevRequest is true only for a direct request from this machine.
// cloudflared also connects from here, but it always names the visitor.
func isDevRequest(r *http.Request) bool {
	return r.Header.Get("X-Debug-Dev-Access") == "1" && isLoopback(r) &&
		r.Header.Get("CF-Connecting-IP") == "" && r.Header.Get("X-Forwarded-For") == ""
}

func isLoopback(r *http.Request) bool { return net.ParseIP(remoteHost(r)).IsLoopback() }

func remoteHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// clientIP trusts the Cloudflare header only from the local tunnel.
func clientIP(r *http.Request) string {
	if ip := r.Header.Get("CF-Connecting-IP"); ip != "" && isLoopback(r) {
		return ip
	}
	return remoteHost(r)
}
