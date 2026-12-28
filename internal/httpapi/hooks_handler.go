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
	"unicode"
	"unicode/utf8"

	"github.com/drTragger/mykola-miniapp/internal/push"
)

const maxHookBody = 1 << 20

type arrImage struct {
	CoverType string `json:"coverType"`
	RemoteURL string `json:"remoteUrl"`
}

type arrEvent struct {
	EventType string `json:"eventType"`
	Series    *struct {
		Title  string     `json:"title"`
		Images []arrImage `json:"images"`
	} `json:"series"`
	Episodes []struct {
		Season int    `json:"seasonNumber"`
		Number int    `json:"episodeNumber"`
		Title  string `json:"title"`
	} `json:"episodes"`
	Movie *struct {
		Title  string     `json:"title"`
		Year   int        `json:"year"`
		Images []arrImage `json:"images"`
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
	Image   string `json:"image"`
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
			writeError(w, http.StatusUnauthorized, "unauthorized")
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
			writeError(w, http.StatusBadRequest, "invalid body")
			return
		}
		if ok {
			msg.URL = "/?tab=notifications"
			msg.Source = source
			if !strings.HasPrefix(msg.Image, "https://") {
				msg.Image = ""
			}
			// Delivery outlives this request, so it must not use the request context.
			if err := notify(context.Background(), msg); err != nil {
				log.Printf("hook %s: %v", source, err)
				writeError(w, http.StatusInternalServerError, "push failed")
				return
			}
		}
		writeOK(w)
	}
}

// textHook accepts the text of host watchdogs (UPS, disk, temperature): "⚠️ *Title*: details".
func textHook(token, source string, notify func(context.Context, push.Message) error) http.HandlerFunc {
	authorized := hookAuth(token)

	return func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxHookBody)
		text := strings.TrimSpace(r.PostFormValue("text"))
		if text == "" {
			writeError(w, http.StatusBadRequest, "text is required")
			return
		}
		msg := textMessage(source, text)
		msg.URL = "/?tab=notifications"
		if err := notify(context.Background(), msg); err != nil {
			log.Printf("hook text: %v", err)
			writeError(w, http.StatusInternalServerError, "push failed")
			return
		}
		writeOK(w)
	}
}

func textMessage(source, text string) push.Message {
	msg := push.Message{Title: "Mykola", Body: text, Source: source, Level: push.LevelInfo}
	if parts := strings.SplitN(text, "*", 3); len(parts) == 3 {
		msg.Title = parts[0] + parts[1]
		msg.Body = sentence(strings.ReplaceAll(parts[2], "*", ""))
	}

	// The scripts mark severity with the leading emoji.
	for prefix, level := range map[string]string{
		"⛔": push.LevelCritical, "🚨": push.LevelCritical, "🛑": push.LevelCritical,
		"⚠": push.LevelWarning, "🔋": push.LevelWarning, "✅": push.LevelSuccess,
	} {
		if strings.HasPrefix(text, prefix) {
			msg.Level = level
		}
	}
	if source == "system" {
		switch {
		case strings.Contains(text, "/data*") || strings.Contains(text, "Диск /data") || strings.Contains(text, "Системний диск"):
			msg.Source = "disk"
		case strings.Contains(text, "CPU") || strings.Contains(text, "°C"):
			msg.Source = "temperature"
		case strings.Contains(strings.ToLower(text), "бекап"):
			msg.Source = "backup"
		}
	}
	return msg
}

// sentence turns the rest of a line that began with the title into text of its own:
// no leading punctuation, a capital first letter.
func sentence(s string) string {
	s = strings.TrimLeft(s, ":.,;—– ")
	first, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(first)) + s[size:]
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
		return push.Message{Title: app, Body: "Сповіщення підключено 🎉", Level: push.LevelInfo}, true
	case "Download":
		if e.Movie != nil {
			return push.Message{Title: "🎬 Можна дивитися", Body: arrSubject(e), Level: push.LevelSuccess, Image: arrPoster(e)}, true
		}
		return push.Message{Title: "📺 Можна дивитися", Body: arrSubject(e), Level: push.LevelSuccess, Image: arrPoster(e)}, true
	case "ManualInteractionRequired":
		return push.Message{Title: "⚠️ " + app + ": потрібна твоя дія", Body: arrSubject(e), Level: push.LevelWarning, Image: arrPoster(e)}, true
	case "Health":
		return push.Message{Title: "⚠️ " + app + ": проблема", Body: e.Message, Level: push.LevelWarning}, true
	case "ApplicationUpdate":
		return push.Message{Title: "⬆️ " + app + " оновлено", Body: e.Message, Level: push.LevelInfo}, true
	case "HealthRestored":
		return push.Message{Title: "✅ " + app + ": проблему усунуто", Body: e.Message, Level: push.LevelSuccess}, true
	}
	return push.Message{}, false
}

func arrPoster(e arrEvent) string {
	var images []arrImage
	if e.Movie != nil {
		images = e.Movie.Images
	} else if e.Series != nil {
		images = e.Series.Images
	}
	for _, image := range images {
		if image.CoverType == "poster" {
			// TMDB serves the original by default; the page shows a thumbnail.
			return strings.Replace(image.RemoteURL, "/t/p/original/", "/t/p/w185/", 1)
		}
	}
	return ""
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
		return push.Message{Title: "Jellyseerr", Body: "Сповіщення підключено 🎉", Level: push.LevelInfo}, true
	case "MEDIA_PENDING":
		return push.Message{Title: "🙋 Новий запит", Body: body, Level: push.LevelInfo, Image: e.Image}, true
	case "MEDIA_APPROVED", "MEDIA_AUTO_APPROVED":
		return push.Message{Title: "👍 Запит схвалено", Body: body, Level: push.LevelSuccess, Image: e.Image}, true
	case "MEDIA_FAILED":
		return push.Message{Title: "⚠️ Запит не вдалося виконати", Body: body, Level: push.LevelWarning, Image: e.Image}, true
	case "ISSUE_CREATED":
		return push.Message{Title: "🛠 Нова проблема", Body: withDetail(e.Subject, e.Message), Level: push.LevelWarning, Image: e.Image}, true
	case "ISSUE_REOPENED":
		return push.Message{Title: "🛠 Проблему відкрито знову", Body: withDetail(e.Subject, e.Message), Level: push.LevelWarning, Image: e.Image}, true
	case "ISSUE_RESOLVED":
		return push.Message{Title: "✅ Проблему вирішено", Body: e.Subject, Level: push.LevelSuccess, Image: e.Image}, true
	case "ISSUE_COMMENT":
		detail := e.Message
		if e.Comment != nil {
			detail = e.Comment.By + ": " + e.Comment.Message
		}
		return push.Message{Title: "💬 Коментар до проблеми", Body: withDetail(e.Subject, detail), Level: push.LevelInfo, Image: e.Image}, true
	}
	return push.Message{}, false
}

func withDetail(subject, detail string) string {
	if detail == "" {
		return subject
	}
	return subject + "\n" + detail
}
