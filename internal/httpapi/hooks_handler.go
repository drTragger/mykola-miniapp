package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/drTragger/mykola-miniapp/internal/push"
)

const maxHookBody = 1 << 20

type arrEvent struct {
	EventType string `json:"eventType"`
	Series    *struct {
		Title string `json:"title"`
	} `json:"series"`
	Episodes []struct {
		Season int    `json:"seasonNumber"`
		Number int    `json:"episodeNumber"`
		Title  string `json:"title"`
	} `json:"episodes"`
	Movie *struct {
		Title string `json:"title"`
		Year  int    `json:"year"`
	} `json:"movie"`
	DownloadInfo struct {
		Title string `json:"title"`
	} `json:"downloadInfo"`
	Message string `json:"message"`
}

type seerrEvent struct {
	Type    string `json:"notification_type"`
	Subject string `json:"subject"`
	Message string `json:"message"`
	Request *struct {
		By string `json:"requestedBy_username"`
	} `json:"request"`
	Comment *struct {
		Message string `json:"comment_message"`
		By      string `json:"commentedBy_username"`
	} `json:"comment"`
}

// hooksHandler turns webhooks from local apps into push notifications.
// The token only allows sending notifications, never access to the dashboard.
func hooksHandler(token string, notify func(context.Context, push.Message) error) http.HandlerFunc {
	authorized := hookAuth(token)

	return func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			writeJSON(w, http.StatusUnauthorized, apiError{"unauthorized"})
			return
		}

		source := r.PathValue("source")
		var parse func(*json.Decoder) (push.Message, bool, error)
		switch source {
		case "sonarr", "radarr", "prowlarr":
			parse = func(d *json.Decoder) (push.Message, bool, error) {
				var e arrEvent
				err := d.Decode(&e)
				msg, ok := arrMessage(source, e)
				return msg, ok, err
			}
		case "jellyseerr":
			parse = func(d *json.Decoder) (push.Message, bool, error) {
				var e seerrEvent
				err := d.Decode(&e)
				msg, ok := seerrMessage(e)
				return msg, ok, err
			}
		default:
			http.NotFound(w, r)
			return
		}

		msg, ok, err := parse(json.NewDecoder(http.MaxBytesReader(w, r.Body, maxHookBody)))
		if err != nil {
			log.Printf("hook %s: %v", source, err)
			writeJSON(w, http.StatusBadRequest, apiError{"invalid body"})
			return
		}
		if ok {
			msg.URL = "/?tab=notifications"
			// Delivery outlives this request, so it must not use the request context.
			if err := notify(context.Background(), msg); err != nil {
				log.Printf("hook %s: %v", source, err)
				writeJSON(w, http.StatusInternalServerError, apiError{"push failed"})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

// textHook accepts the text host watchdogs (UPS, disk, temperature) also send to Telegram: "⚠️ *Title*: details".
func textHook(token string, notify func(context.Context, push.Message) error) http.HandlerFunc {
	authorized := hookAuth(token)

	return func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			writeJSON(w, http.StatusUnauthorized, apiError{"unauthorized"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxHookBody)
		text := strings.TrimSpace(r.PostFormValue("text"))
		if text == "" {
			writeJSON(w, http.StatusBadRequest, apiError{"text is required"})
			return
		}
		msg := textMessage(text)
		msg.URL = "/?tab=notifications"
		if err := notify(context.Background(), msg); err != nil {
			log.Printf("hook text: %v", err)
			writeJSON(w, http.StatusInternalServerError, apiError{"push failed"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func textMessage(text string) push.Message {
	parts := strings.SplitN(text, "*", 3)
	if len(parts) != 3 {
		return push.Message{Title: "Mykola", Body: text}
	}
	return push.Message{Title: parts[0] + parts[1], Body: strings.TrimLeft(strings.ReplaceAll(parts[2], "*", ""), ":. ")}
}

// hookAuth accepts the token as a Bearer header or, for apps that cannot set
// headers (Prowlarr), as the Basic auth password.
func hookAuth(token string) func(*http.Request) bool {
	want := sha256.Sum256([]byte(token))
	return func(r *http.Request) bool {
		given, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if _, password, ok := r.BasicAuth(); ok {
			given = password
		}
		got := sha256.Sum256([]byte(given))
		return token != "" && subtle.ConstantTimeCompare(want[:], got[:]) == 1
	}
}

func arrMessage(source string, e arrEvent) (push.Message, bool) {
	app := map[string]string{"sonarr": "Sonarr", "radarr": "Radarr", "prowlarr": "Prowlarr"}[source]

	switch e.EventType {
	case "Test":
		return push.Message{Title: app, Body: "Сповіщення підключено 🎉"}, true
	case "Download":
		if e.Movie != nil {
			return push.Message{Title: "🎬 Можна дивитися", Body: arrSubject(e)}, true
		}
		return push.Message{Title: "📺 Можна дивитися", Body: arrSubject(e)}, true
	case "ManualInteractionRequired":
		return push.Message{Title: "⚠️ " + app + ": потрібна твоя дія", Body: arrSubject(e)}, true
	case "Health":
		return push.Message{Title: "⚠️ " + app + ": проблема", Body: e.Message}, true
	case "ApplicationUpdate":
		return push.Message{Title: "⬆️ " + app + " оновлено", Body: e.Message}, true
	case "HealthRestored":
		return push.Message{Title: "✅ " + app + ": проблему усунуто", Body: e.Message}, true
	}
	return push.Message{}, false
}

func arrSubject(e arrEvent) string {
	switch {
	case e.Movie != nil && e.Movie.Year > 0:
		return fmt.Sprintf("%s (%d)", e.Movie.Title, e.Movie.Year)
	case e.Movie != nil:
		return e.Movie.Title
	case e.Series == nil:
		return e.DownloadInfo.Title
	case len(e.Episodes) == 0:
		return e.Series.Title
	case len(e.Episodes) == 1:
		ep := e.Episodes[0]
		text := fmt.Sprintf("%s, S%02dE%02d", e.Series.Title, ep.Season, ep.Number)
		if ep.Title != "" {
			text += ": " + ep.Title
		}
		return text
	}

	season := e.Episodes[0].Season
	for _, ep := range e.Episodes {
		if ep.Season != season {
			return fmt.Sprintf("%s, серій: %d", e.Series.Title, len(e.Episodes))
		}
	}
	return fmt.Sprintf("%s, сезон %d, серій: %d", e.Series.Title, season, len(e.Episodes))
}

func seerrMessage(e seerrEvent) (push.Message, bool) {
	body := e.Subject
	if e.Request != nil && e.Request.By != "" {
		body += "\nЗапит від: " + e.Request.By
	}

	switch e.Type {
	case "TEST_NOTIFICATION":
		return push.Message{Title: "Jellyseerr", Body: "Сповіщення підключено 🎉"}, true
	case "MEDIA_PENDING":
		return push.Message{Title: "🙋 Новий запит", Body: body}, true
	case "MEDIA_APPROVED", "MEDIA_AUTO_APPROVED":
		return push.Message{Title: "👍 Запит схвалено", Body: body}, true
	case "MEDIA_FAILED":
		return push.Message{Title: "⚠️ Запит не вдалося виконати", Body: body}, true
	case "ISSUE_CREATED":
		return push.Message{Title: "🛠 Нова проблема", Body: withDetail(e.Subject, e.Message)}, true
	case "ISSUE_REOPENED":
		return push.Message{Title: "🛠 Проблему відкрито знову", Body: withDetail(e.Subject, e.Message)}, true
	case "ISSUE_RESOLVED":
		return push.Message{Title: "✅ Проблему вирішено", Body: e.Subject}, true
	case "ISSUE_COMMENT":
		detail := e.Message
		if e.Comment != nil {
			detail = e.Comment.By + ": " + e.Comment.Message
		}
		return push.Message{Title: "💬 Коментар до проблеми", Body: withDetail(e.Subject, detail)}, true
	}
	return push.Message{}, false
}

func withDetail(subject, detail string) string {
	if detail == "" {
		return subject
	}
	return subject + "\n" + detail
}
