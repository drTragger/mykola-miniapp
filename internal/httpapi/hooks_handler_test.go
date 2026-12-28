package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/drTragger/mykola-miniapp/internal/push"
)

func TestHooks(t *testing.T) {
	var sent []push.Message
	mux := http.NewServeMux()
	mux.Handle("POST /api/hooks/{source}", hooksHandler("secret", func(_ context.Context, m push.Message) error {
		sent = append(sent, m)
		return nil
	}))

	for _, tc := range []struct {
		name, source, auth, body string
		code                     int
		want                     string // "" means no push
	}{
		{"no token", "sonarr", "", `{"eventType":"Test"}`, 401, ""},
		{"wrong token", "sonarr", "Bearer nope", `{"eventType":"Test"}`, 401, ""},
		{"unknown app", "other", "Bearer secret", `{}`, 404, ""},
		{"bad json", "radarr", "Bearer secret", `nope`, 400, ""},
		{"episode", "sonarr", "Bearer secret", `{"eventType":"Download","series":{"title":"Severance"},"episodes":[{"seasonNumber":2,"episodeNumber":3,"title":"Who Is Alive?"}]}`, 200, "Severance, S02E03: Who Is Alive?"},
		{"season", "sonarr", "Bearer secret", `{"eventType":"Download","series":{"title":"Dark"},"episodes":[{"seasonNumber":1,"episodeNumber":1},{"seasonNumber":1,"episodeNumber":2}]}`, 200, "Dark, сезон 1, серій: 2"},
		{"movie", "radarr", "Bearer secret", `{"eventType":"Download","movie":{"title":"Dune","year":2021}}`, 200, "Dune (2021)"},
		{"stuck import", "radarr", "Bearer secret", `{"eventType":"ManualInteractionRequired","downloadInfo":{"title":"x.mkv"}}`, 200, "x.mkv"},
		{"health", "radarr", "Bearer secret", `{"eventType":"Health","level":"error","message":"No indexers"}`, 200, "No indexers"},
		{"ignored", "sonarr", "Bearer secret", `{"eventType":"Grab"}`, 200, ""},
		{"request", "jellyseerr", "Bearer secret", `{"notification_type":"MEDIA_PENDING","subject":"Dune (2021)","media":{},"request":{"requestedBy_username":"guest"},"issue":null,"extra":[]}`, 200, "Dune (2021)\nЗапит від: guest"},
		{"app update", "sonarr", "Bearer secret", `{"eventType":"ApplicationUpdate","message":"Updated to 4.1"}`, 200, "Updated to 4.1"},
		{"prowlarr", "prowlarr", "Bearer secret", `{"eventType":"Health","message":"Indexers unavailable"}`, 200, "Indexers unavailable"},
		{"basic auth", "prowlarr", "Basic bXlrb2xhOnNlY3JldA==", `{"eventType":"Test"}`, 200, "Сповіщення підключено 🎉"},
		{"wrong basic auth", "prowlarr", "Basic bXlrb2xhOm5vcGU=", `{"eventType":"Test"}`, 401, ""},
		{"issue", "jellyseerr", "Bearer secret", `{"notification_type":"ISSUE_CREATED","subject":"Dune","message":"No sound","issue":{"issue_type":"AUDIO"}}`, 200, "Dune\nNo sound"},
		{"comment", "jellyseerr", "Bearer secret", `{"notification_type":"ISSUE_COMMENT","subject":"Dune","comment":{"comment_message":"fixed?","commentedBy_username":"guest"}}`, 200, "Dune\nguest: fixed?"},
		{"available is left to arr", "jellyseerr", "Bearer secret", `{"notification_type":"MEDIA_AVAILABLE","subject":"Dune"}`, 200, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sent = nil
			r := httptest.NewRequest("POST", "/api/hooks/"+tc.source, strings.NewReader(tc.body))
			r.Header.Set("Authorization", tc.auth)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != tc.code {
				t.Fatalf("code %d, want %d", w.Code, tc.code)
			}
			got := ""
			if len(sent) > 0 {
				got = sent[0].Body
			}
			if got != tc.want {
				t.Fatalf("push %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTextHook(t *testing.T) {
	var got push.Message
	h := textHook("secret", "ups", func(_ context.Context, m push.Message) error { got = m; return nil })
	for text, want := range map[string]push.Message{
		"🔋 *Перехід на батарею*: 98% • 5 год":                     {Title: "🔋 Перехід на батарею", Body: "98% • 5 год"},
		"⚠️ *UPS не відповідає по I2C*. Можливо завис контролер.": {Title: "⚠️ UPS не відповідає по I2C", Body: "Можливо завис контролер."},
		"plain": {Title: "Mykola", Body: "plain"},
		"🚨 *mykola-1*: температура CPU: *85°C*":        {Title: "🚨 mykola-1", Body: "Температура CPU: 85°C"},
		"✅ *Диск /data відновлено*, сервіси запущено.": {Title: "✅ Диск /data відновлено", Body: "Сервіси запущено."},
		"⚠️ *Диск /data відпав* — відновлюю.":          {Title: "⚠️ Диск /data відпав", Body: "Відновлюю."},
		"✅ *Готово*": {Title: "✅ Готово"},
	} {
		for auth, code := range map[string]int{"Bearer secret": 200, "": 401} {
			got = push.Message{}
			r := httptest.NewRequest("POST", "/", strings.NewReader(url.Values{"text": {text}}.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Authorization", auth)
			w := httptest.NewRecorder()
			h(w, r)
			if w.Code != code || (code == 200 && (got.Title != want.Title || got.Body != want.Body)) || (code != 200 && got.Title != "") {
				t.Fatalf("%q auth %q: code %d, got %+v", text, auth, w.Code, got)
			}
		}
	}
}

func TestMessageDetails(t *testing.T) {
	for text, want := range map[string][2]string{
		"⛔ */data*: fsck":                        {"disk", push.LevelCritical},
		"✅ *Диск /data відновлено*, ok":          {"disk", push.LevelSuccess},
		"⚠️ *Диск /data: нові помилки*: 1 → 2":   {"disk", push.LevelWarning},
		"⛔ *Системний диск виходить з ладу*: x":  {"disk", push.LevelCritical},
		"⚠️ *mykola-1*: температура CPU: *76°C*": {"temperature", push.LevelWarning},
		"⚠️ *Бекап не вдався*: x":                {"backup", push.LevelWarning},
		"щось": {"system", push.LevelInfo},
	} {
		if m := textMessage("system", text); m.Source != want[0] || m.Level != want[1] {
			t.Errorf("%q: %s %s", text, m.Source, m.Level)
		}
	}

	var e arrEvent
	if err := json.Unmarshal([]byte(`{"eventType":"Download","movie":{"title":"Dune","images":[
		{"coverType":"fanart","remoteUrl":"https://x/f.jpg"},
		{"coverType":"poster","remoteUrl":"https://image.tmdb.org/t/p/original/p.jpg"}]}}`), &e); err != nil {
		t.Fatal(err)
	}
	if m, _ := arrMessage("radarr", e); m.Image != "https://image.tmdb.org/t/p/w185/p.jpg" || m.Level != push.LevelSuccess {
		t.Fatalf("poster: %+v", m)
	}
}
