package httpapi

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/drTragger/mykola-miniapp/internal/auth"
	"github.com/drTragger/mykola-miniapp/internal/push"
)

const (
	inboxPageSize = 30
	// Attempts to sign in per client and minute.
	authRateLimit = 30
)

func registerAuthRoutes(mux *http.ServeMux, svc *auth.Service, a access) {
	limiter := newRateLimiter(authRateLimit, time.Minute)

	mux.HandleFunc("GET /api/auth/status", func(w http.ResponseWriter, r *http.Request) {
		_, ok := svc.Session(r)
		writeJSON(w, http.StatusOK, map[string]bool{"authenticated": ok})
	})

	mux.HandleFunc("POST /api/auth/register/begin", limiter.wrap(func(w http.ResponseWriter, r *http.Request) {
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
	}))

	mux.HandleFunc("POST /api/auth/login/begin", limiter.wrap(func(w http.ResponseWriter, r *http.Request) {
		options, err := svc.BeginLogin()
		if err != nil {
			authFailed(w, "login begin", err)
			return
		}
		writeJSON(w, http.StatusOK, options)
	}))

	finish := func(name string, fn func([]byte, *http.Request) (string, error)) http.HandlerFunc {
		return limiter.wrap(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBody))
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid body")
				return
			}
			token, err := fn(body, r)
			if err != nil {
				authFailed(w, name, err)
				return
			}
			http.SetCookie(w, auth.Cookie(token))
			writeOK(w)
		})
	}
	mux.HandleFunc("POST /api/auth/register/finish", finish("register finish", func(body []byte, r *http.Request) (string, error) {
		return svc.FinishRegistration(body, deviceName(r.UserAgent()))
	}))
	mux.HandleFunc("POST /api/auth/login/finish", finish("login finish", func(body []byte, _ *http.Request) (string, error) {
		return svc.FinishLogin(body)
	}))

	mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if !svc.SameOrigin(r) {
			writeError(w, http.StatusForbidden, "bad origin")
			return
		}
		if err := svc.Logout(r); err != nil {
			log.Printf("logout: %v", err)
			writeError(w, http.StatusInternalServerError, "logout failed")
			return
		}
		http.SetCookie(w, auth.Cookie(""))
		writeOK(w)
	})

	mux.Handle("GET /api/auth/devices", a.owner(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		devices, err := svc.Devices(r)
		if err != nil {
			serverError(w, "devices", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
	})))
	mux.Handle("DELETE /api/auth/devices/{id}", a.fresh(func(w http.ResponseWriter, r *http.Request) {
		switch err := svc.RemoveDevice(r.PathValue("id")); {
		case err == nil:
			writeOK(w)
		case errors.Is(err, auth.ErrLastDevice):
			writeError(w, http.StatusConflict, "Це останній passkey, без нього не вийде увійти")
		case errors.Is(err, auth.ErrUnknownDevice):
			writeError(w, http.StatusNotFound, "Такого passkey вже немає")
		default:
			serverError(w, "remove device", err)
		}
	}))
	mux.Handle("POST /api/auth/logout-others", a.fresh(func(w http.ResponseWriter, r *http.Request) {
		if err := svc.LogoutOthers(r); err != nil {
			serverError(w, "logout others", err)
			return
		}
		writeOK(w)
	}))
}

func deviceName(userAgent string) string {
	for _, name := range []string{"iPhone", "iPad", "Android", "Macintosh", "Windows", "Linux"} {
		if strings.Contains(userAgent, name) {
			return strings.Replace(name, "Macintosh", "Mac", 1)
		}
	}
	return ""
}

// register adds a route that only the owner may call.
type register func(pattern string, h http.HandlerFunc)

func registerPushRoutes(owner register, svc *push.Service) {
	owner("GET /api/push/key", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"key": svc.PublicKey()})
	})

	owner("POST /api/push/subscribe", func(w http.ResponseWriter, r *http.Request) {
		var sub webpush.Subscription
		if !readJSON(w, r, &sub) {
			return
		}
		if err := svc.Subscribe(sub); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeOK(w)
	})

	owner("POST /api/push/unsubscribe", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Endpoint string `json:"endpoint"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		if err := svc.Unsubscribe(req.Endpoint); err != nil {
			serverError(w, "notifications", err)
			return
		}
		writeOK(w)
	})

	owner("POST /api/push/test", func(w http.ResponseWriter, r *http.Request) {
		// Delivery outlives this request, so it must not use the request context.
		if err := svc.Broadcast(context.Background(), push.Message{
			Title: "Mykola Hub", Body: "Сповіщення працюють 🎉", URL: "/", Tag: "test",
			Source: "app", Level: push.LevelInfo,
		}); err != nil {
			serverError(w, "notifications", err)
			return
		}
		writeOK(w)
	})
}

func registerInboxRoutes(owner register, svc *push.Service) {
	owner("GET /api/notifications", func(w http.ResponseWriter, r *http.Request) {
		before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
		items, more, err := svc.Notifications(before, inboxPageSize)
		if err != nil {
			serverError(w, "notifications", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "hasMore": more})
	})

	owner("GET /api/notifications/unread", func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		count, latest, err := svc.Unread(after)
		if err != nil {
			serverError(w, "notifications", err)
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
				writeError(w, http.StatusBadRequest, "invalid id")
				return
			}
			if err := fn(id); err != nil {
				serverError(w, "notifications", err)
				return
			}
			writeOK(w)
		}
	}
	owner("DELETE /api/notifications/{id}", remove("id", svc.DeleteNotification))
	owner("DELETE /api/notifications", remove("upTo", svc.ClearNotifications))
}

func authFailed(w http.ResponseWriter, step string, err error) {
	log.Printf("auth %s: %v", step, err)
	switch {
	case errors.Is(err, auth.ErrBadCode):
		writeError(w, http.StatusUnauthorized, "Код неправильний або прострочений")
	case errors.Is(err, auth.ErrFlow):
		writeError(w, http.StatusUnauthorized, "Спроба застаріла, повтори ще раз")
	default:
		writeError(w, http.StatusUnauthorized, "Не вдалося підтвердити passkey")
	}
}
