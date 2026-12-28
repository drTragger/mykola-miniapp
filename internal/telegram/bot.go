// Package telegram runs the fallback bot with power commands.
package telegram

import (
	"context"
	"log"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/drTragger/mykola-miniapp/internal/config"
)

func StartBot(ctx context.Context, cfg config.Config) {
	if cfg.Telegram.Token == "" {
		log.Println("Telegram bot disabled (no token)")
		return
	}

	bot := connect(ctx, cfg.Telegram.Token)
	if bot == nil {
		return
	}

	log.Println("Telegram bot started:", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)
	defer bot.StopReceivingUpdates()

	for {
		select {
		case <-ctx.Done():
			log.Println("Telegram bot stopping...")
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			if update.Message == nil {
				continue
			}
			handleMessage(bot, cfg, update.Message)
		}
	}
}

// connect keeps retrying: at boot the network/DNS may not be ready yet,
// and giving up on the first failure leaves the bot dead until a manual restart.
func connect(ctx context.Context, token string) *tgbotapi.BotAPI {
	delay := 2 * time.Second

	for {
		bot, err := tgbotapi.NewBotAPI(token)
		if err == nil {
			return bot
		}

		// The error text contains the request URL, which embeds the bot token.
		msg := strings.ReplaceAll(err.Error(), token, "***")
		log.Printf("telegram bot init failed, retry in %s: %s", delay, msg)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}

		if delay < time.Minute {
			delay *= 2
		}
	}
}
