package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func signTestInitData(botToken string, values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+values[key])
	}
	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secretMAC.Write([]byte(botToken))
	secret := secretMAC.Sum(nil)
	checkMAC := hmac.New(sha256.New, secret)
	_, _ = checkMAC.Write([]byte(strings.Join(lines, "\n")))
	values["hash"] = hex.EncodeToString(checkMAC.Sum(nil))

	query := url.Values{}
	for key, value := range values {
		query.Set(key, value)
	}
	return query.Encode()
}

func TestValidateInitData(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	values := map[string]string{
		"auth_date": strconv.FormatInt(now.Unix(), 10),
		"user":      `{"id":123456789,"first_name":"Иван","username":"ivan"}`,
	}
	initData := signTestInitData("123:test-token", values)

	user, err := ValidateInitData(initData, "123:test-token", now, 24*time.Hour)
	if err != nil {
		t.Fatalf("ValidateInitData: %v", err)
	}
	if user.ID != 123456789 || user.FirstName != "Иван" {
		t.Fatalf("user = %+v", user)
	}
}

func TestValidateInitDataRejectsBadHash(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	values := map[string]string{
		"auth_date": strconv.FormatInt(now.Unix(), 10),
		"user":      `{"id":1,"first_name":"Test"}`,
	}
	initData := signTestInitData("123:test-token", values)
	initData = strings.Replace(initData, "hash=", "hash=00", 1)

	if _, err := ValidateInitData(initData, "123:test-token", now, 24*time.Hour); err == nil {
		t.Fatal("ожидалась ошибка подписи")
	}
}

func TestValidateInitDataRejectsExpired(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	values := map[string]string{
		"auth_date": strconv.FormatInt(now.Add(-48*time.Hour).Unix(), 10),
		"user":      `{"id":1,"first_name":"Test"}`,
	}
	initData := signTestInitData("123:test-token", values)

	if _, err := ValidateInitData(initData, "123:test-token", now, 24*time.Hour); err == nil {
		t.Fatal("ожидалась ошибка устаревшего initData")
	}
}
