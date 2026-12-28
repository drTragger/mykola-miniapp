package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// telegramInitDataMaxAge limits how long leaked init data stays usable.
const telegramInitDataMaxAge = 24 * time.Hour

type telegramInitDataUser struct {
	ID int64 `json:"id"`
}

// validateTelegramInitData checks the signature Telegram adds to the page parameters.
func validateTelegramInitData(initDataRaw string, botToken string) (int64, bool) {
	// Without a token the signing key is public knowledge, so anyone could forge the data.
	if botToken == "" {
		return 0, false
	}

	values, err := url.ParseQuery(initDataRaw)
	if err != nil {
		return 0, false
	}

	hash := values.Get("hash")
	if hash == "" {
		return 0, false
	}

	values.Del("hash")

	dataCheckParts := make([]string, 0, len(values))
	for key, vals := range values {
		if len(vals) == 0 {
			continue
		}
		dataCheckParts = append(dataCheckParts, key+"="+vals[0])
	}
	sort.Strings(dataCheckParts)

	dataCheckString := strings.Join(dataCheckParts, "\n")

	secretOuter := hmac.New(sha256.New, []byte("WebAppData"))
	secretOuter.Write([]byte(botToken))
	secretKey := secretOuter.Sum(nil)

	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expectedHash), []byte(hash)) {
		return 0, false
	}

	userRaw := values.Get("user")
	if userRaw == "" {
		return 0, false
	}

	var user telegramInitDataUser
	if err := json.Unmarshal([]byte(userRaw), &user); err != nil {
		return 0, false
	}

	if user.ID == 0 {
		return 0, false
	}

	authUnix, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil || time.Since(time.Unix(authUnix, 0)) > telegramInitDataMaxAge {
		return 0, false
	}

	return user.ID, true
}
