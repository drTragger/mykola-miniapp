package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/push"
)

const (
	maxAuthBody   = 64 << 10
	inboxPageSize = 30
	// Shutdown and reboot need a passkey check this recent.
	powerPasskeyMaxAge = 5 * time.Minute
)

type apiError struct {
	Error string `json:"error"`
}

// ownerAuth accepts a passkey session, otherwise falls back to the Telegram check.
func ownerAuth(svc *auth.Service, cfg config.Config, next http.Handler) http.Handler {
	telegram := telegramAuthMiddleware(cfg, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := svc.Session(r); !ok {
			telegram.ServeHTTP(w, r)
			return
		}
		if !svc.SameOrigin(r) {
			writeJSON(w, http.StatusForbidden, apiError{"bad origin"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func powerAuth(svc *auth.Service, cfg config.Config, next http.Handler) http.Handler {
	telegram := strictAdminAuth(cfg, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verifiedAt, ok := svc.Session(r)
		if !ok {
			telegram.ServeHTTP(w, r)
			return
		}
		if !svc.SameOrigin(r) {
			writeJSON(w, http.StatusForbidden, powerResponse{Error: "bad origin"})
			return
		}
		if time.Since(verifiedAt) > powerPasskeyMaxAge {
			writeJSON(w, http.StatusForbidden, powerResponse{Error: "passkey confirmation required"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func registerAuthRoutes(mux *http.ServeMux, svc *auth.Service) {
	mux.HandleFunc("GET /api/auth/status", func(w http.ResponseWriter, r *http.Request) {
		_, ok := svc.Session(r)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]bool{"authenticated": ok})
	})

	mux.HandleFunc("POST /api/auth/register/begin", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Code string `json:"code"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		options, err := svc.BeginRegistration(req.Code)
		if err != nil {
			authFailed(w, "register begin", err)
			return
		}
		writeJSON(w, http.StatusOK, options)
	})

	mux.HandleFunc("POST /api/auth/login/begin", func(w http.ResponseWriter, r *http.Request) {
		options, err := svc.BeginLogin()
		if err != nil {
			authFailed(w, "login begin", err)
			return
		}
		writeJSON(w, http.StatusOK, options)
	})

	finish := func(name string, fn func([]byte) (string, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAuthBody))
			if err != nil {
				writeJSON(w, http.StatusBadRequest, apiError{"invalid body"})
				return
			}
			token, err := fn(body)
			if err != nil {
				authFailed(w, name, err)
				return
			}
			http.SetCookie(w, auth.Cookie(token))
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		}
	}
	mux.HandleFunc("POST /api/auth/register/finish", finish("register finish", svc.FinishRegistration))
	mux.HandleFunc("POST /api/auth/login/finish", finish("login finish", svc.FinishLogin))

	mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if !svc.SameOrigin(r) {
			writeJSON(w, http.StatusForbidden, apiError{"bad origin"})
			return
		}
		if err := svc.Logout(r); err != nil {
			log.Printf("logout: %v", err)
			writeJSON(w, http.StatusInternalServerError, apiError{"logout failed"})
			return
		}
		http.SetCookie(w, auth.Cookie(""))
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
}

func registerPushRoutes(mux *http.ServeMux, svc *push.Service) {
	mux.HandleFunc("GET /api/push/key", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"key": svc.PublicKey()})
	})

	mux.HandleFunc("POST /api/push/subscribe", func(w http.ResponseWriter, r *http.Request) {
		var sub webpush.Subscription
		if !readJSON(w, r, &sub) {
			return
		}
		if err := svc.Subscribe(sub); err != nil {
			writeJSON(w, http.StatusBadRequest, apiError{err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/push/unsubscribe", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Endpoint string `json:"endpoint"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		if err := svc.Unsubscribe(req.Endpoint); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/push/test", func(w http.ResponseWriter, r *http.Request) {
		// Delivery outlives this request, so it must not use the request context.
		if err := svc.Broadcast(context.Background(), push.Message{
			Title: "Mykola Hub", Body: "Сповіщення працюють 🎉", URL: "/", Tag: "test",
			Source: "app", Level: push.LevelInfo,
		}); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
}

func registerInboxRoutes(mux *http.ServeMux, svc *push.Service) {
	mux.HandleFunc("GET /api/notifications", func(w http.ResponseWriter, r *http.Request) {
		before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
		items, more, err := svc.Notifications(before, inboxPageSize)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "hasMore": more})
	})

	mux.HandleFunc("GET /api/notifications/unread", func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		count, latest, err := svc.Unread(after)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]int64{"count": count, "latestId": latest})
	})

	remove := func(param string, fn func(int64) error) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			raw := r.PathValue(param)
			if raw == "" {
				raw = r.URL.Query().Get(param)
			}
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, apiError{"invalid id"})
				return
			}
			if err := fn(id); err != nil {
				writeJSON(w, http.StatusInternalServerError, apiError{err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		}
	}
	mux.HandleFunc("DELETE /api/notifications/{id}", remove("id", svc.DeleteNotification))
	mux.HandleFunc("DELETE /api/notifications", remove("upTo", svc.ClearNotifications))
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAuthBody)).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{"invalid body"})
		return false
	}
	return true
}

func authFailed(w http.ResponseWriter, step string, err error) {
	log.Printf("auth %s: %v", step, err)
	switch {
	case errors.Is(err, auth.ErrBadCode):
		writeJSON(w, http.StatusUnauthorized, apiError{"Код неправильний або прострочений"})
	case errors.Is(err, auth.ErrFlow):
		writeJSON(w, http.StatusUnauthorized, apiError{"Спроба застаріла, повтори ще раз"})
	default:
		writeJSON(w, http.StatusUnauthorized, apiError{"Не вдалося підтвердити passkey"})
	}
}
