// Package config reads config.toml.
package config

import (
	"fmt"
	"strings"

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
		// AllowDevBypass lets "npm run dev" on this machine in without a passkey.
		AllowDevBypass bool `toml:"allow_dev_bypass"`
	} `toml:"debug"`
}

// Load reads the file and fills in defaults.
func Load(path string) (Config, error) {
	var c Config
	if _, err := toml.DecodeFile(path, &c); err != nil {
		return c, fmt.Errorf("load config: %w", err)
	}
	c.Auth.Origin = strings.TrimRight(c.Auth.Origin, "/")
	setDefault(&c.App.Addr, ":8090")
	setDefault(&c.Auth.Origin, "http://localhost:5173")
	setDefault(&c.Push.Subject, "admin@example.com")
	setDefault(&c.QBittorrent.BaseURL, "http://127.0.0.1:8080")
	return c, nil
}

func setDefault(field *string, value string) {
	if *field == "" {
		*field = value
	}
}
