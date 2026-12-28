package config

import (
	"log"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
)

type Config struct {
	App struct {
		Addr string `toml:"addr"`
	} `toml:"app"`

	Telegram struct {
		Token    string  `toml:"token"`
		AdminIDs []int64 `toml:"admin_ids"`
	} `toml:"telegram"`

	QBittorrent struct {
		BaseURL  string `toml:"base_url"`
		Username string `toml:"username"`
		Password string `toml:"password"`
		// ManagedCategories belong to Sonarr/Radarr, which report finished imports themselves.
		ManagedCategories []string `toml:"managed_categories"`
	} `toml:"qbittorrent"`

	Auth struct {
		// Origin is the exact public URL of the app; passkeys are bound to it.
		Origin string `toml:"origin"`
	} `toml:"auth"`

	Push struct {
		// Subject is the contact push services see: an e-mail address or https URL.
		Subject string `toml:"subject"`
	} `toml:"push"`

	Debug struct {
		AllowDevBypass bool `toml:"allow_dev_bypass"`
	}
}

var (
	loadOnce sync.Once
	cached   Config
)

func Load() Config {
	loadOnce.Do(func() {
		if _, err := toml.DecodeFile("config.toml", &cached); err != nil {
			log.Fatal("failed to load config.toml: ", err)
		}

		if cached.App.Addr == "" {
			cached.App.Addr = ":8090"
		}

		cached.Auth.Origin = strings.TrimRight(cached.Auth.Origin, "/")
		if cached.Auth.Origin == "" {
			cached.Auth.Origin = "http://localhost:5173"
		}

		if cached.Push.Subject == "" {
			cached.Push.Subject = "admin@example.com"
		}

		if cached.QBittorrent.BaseURL == "" {
			cached.QBittorrent.BaseURL = "http://127.0.0.1:8080"
		}
	})

	return cached
}
