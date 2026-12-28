package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/power"
)

const powerInitDataMaxAge = 24 * time.Hour

// powerDelay lets the HTTP response reach the client before the host goes down.
var powerDelay = 2 * time.Second

type powerRequest struct {
	Action string `json:"action"`
}

type powerResponse struct {
	OK     bool   `json:"ok"`
	Action string `json:"action,omitempty"`
	Error  string `json:"error,omitempty"`
}

// strictAdminAuth guards destructive endpoints. Unlike telegramAuthMiddleware it never
// honours the dev bypass header, requires an explicit admin list and fresh init data.
func strictAdminAuth(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		initData := r.Header.Get("X-Telegram-Init-Data")
		if initData == "" {
			writeJSON(w, http.StatusUnauthorized, powerResponse{Error: "missing telegram init data"})
			return
		}

		userID, ok := validateTelegramInitData(initData, cfg.Telegram.Token)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, powerResponse{Error: "invalid telegram init data"})
			return
		}

		if len(cfg.Telegram.AdminIDs) == 0 || !slices.Contains(cfg.Telegram.AdminIDs, userID) {
			writeJSON(w, http.StatusForbidden, powerResponse{Error: "forbidden"})
			return
		}

		values, err := url.ParseQuery(initData)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, powerResponse{Error: "invalid telegram init data"})
			return
		}
		authUnix, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
		if err != nil || time.Since(time.Unix(authUnix, 0)) > powerInitDataMaxAge {
			writeJSON(w, http.StatusUnauthorized, powerResponse{Error: "session expired, reopen the app"})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func powerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, powerResponse{Error: "method not allowed"})
		return
	}

	var req powerRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, powerResponse{Error: "invalid body"})
		return
	}

	action, ok := power.Parse(req.Action)
	if !ok {
		writeJSON(w, http.StatusBadRequest, powerResponse{Error: "unknown action"})
		return
	}

	log.Printf("power action requested via API: %s (%s)", action, r.RemoteAddr)
	power.Schedule(action, powerDelay)

	writeJSON(w, http.StatusOK, powerResponse{OK: true, Action: string(action)})
}
