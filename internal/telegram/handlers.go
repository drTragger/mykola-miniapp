package telegram

import (
	"log"
	"slices"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/drTragger/mykola-miniapp/internal/config"
	"github.com/drTragger/mykola-miniapp/internal/power"
)

// maxCommandAge is how old a bot command may be and still be executed.
const maxCommandAge = 60 * time.Second

func handleMessage(bot *tgbotapi.BotAPI, cfg config.Config, msg *tgbotapi.Message) {
	if !msg.IsCommand() {
		return
	}

	// Telegram keeps undelivered updates for up to 24h. After downtime they all arrive at once,
	// so never act on stale commands (a queued /poweroff must not shut the host down hours later).
	if age := time.Since(msg.Time()); age > maxCommandAge {
		log.Printf("ignoring stale command /%s (age %s)", msg.Command(), age.Round(time.Second))
		return
	}

	if msg.From == nil || !slices.Contains(cfg.Telegram.AdminIDs, msg.From.ID) {
		send(bot, msg.Chat.ID, "⛔ Немає доступу")
		return
	}

	switch msg.Command() {
	case "poweroff":
		send(bot, msg.Chat.ID, "⚠️ Вимикаю систему...")
		power.Schedule(power.Poweroff, 2*time.Second)

	case "reboot":
		send(bot, msg.Chat.ID, "🔄 Перезавантажую...")
		power.Schedule(power.Reboot, 2*time.Second)

	case "ping":
		send(bot, msg.Chat.ID, "pong 🏓")

	default:
		send(bot, msg.Chat.ID, "❓ Невідома команда. Доступні: /ping, /reboot, /poweroff")
	}
}

func send(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	_, _ = bot.Send(msg)
}
