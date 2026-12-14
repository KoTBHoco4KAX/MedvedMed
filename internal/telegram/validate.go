package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"medved-triage/internal/model"
)

// ValidateInitData проверяет подпись Telegram.WebApp.initData по алгоритму Bot API:
// secret = HMAC-SHA256(key="WebAppData", message=bot_token),
// hash   = HMAC-SHA256(key=secret, message=data_check_string).
func ValidateInitData(raw, botToken string, now time.Time, maxAge time.Duration) (*model.TelegramUser, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("initData не передан")
	}
	if strings.TrimSpace(botToken) == "" {
		return nil, errors.New("TELEGRAM_BOT_TOKEN не задан")
	}

	values, err := url.ParseQuery(raw)
	if err != nil {
		return nil, fmt.Errorf("разобрать initData: %w", err)
	}

	receivedHash := values.Get("hash")
	if receivedHash == "" {
		return nil, errors.New("в initData нет hash")
	}

	authDateRaw := values.Get("auth_date")
	authDate, err := strconv.ParseInt(authDateRaw, 10, 64)
	if err != nil {
		return nil, errors.New("в initData нет корректного auth_date")
	}
	if maxAge > 0 {
		issuedAt := time.Unix(authDate, 0)
		if now.Sub(issuedAt) > maxAge {
			return nil, errors.New("initData устарел — откройте Mini App заново")
		}
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		if key == "hash" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+values.Get(key))
	}
	dataCheckString := strings.Join(lines, "\n")

	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secretMAC.Write([]byte(botToken))
	secret := secretMAC.Sum(nil)

	checkMAC := hmac.New(sha256.New, secret)
	_, _ = checkMAC.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(checkMAC.Sum(nil))
	if !hmac.Equal([]byte(expectedHash), []byte(receivedHash)) {
		return nil, errors.New("подпись initData недействительна")
	}

	userRaw := values.Get("user")
	if userRaw == "" {
		return nil, errors.New("в initData нет пользователя")
	}
	var user model.TelegramUser
	if err := json.Unmarshal([]byte(userRaw), &user); err != nil {
		return nil, fmt.Errorf("разобрать пользователя Telegram: %w", err)
	}
	if user.ID <= 0 {
		return nil, errors.New("в initData нет id пользователя")
	}
	return &user, nil
}
