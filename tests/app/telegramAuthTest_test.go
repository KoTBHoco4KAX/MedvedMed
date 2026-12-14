package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"medved-triage/internal/model"
)

func signTelegramInitData(botToken string, values map[string]string) string {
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

func TestTelegramAuthRequiresProfileThenSavesIt(t *testing.T) {
	st, err := openStore(filepath.Join(t.TempDir(), "telegram-auth.db"))
	if err != nil {
		t.Fatalf("openStore: %v", err)
	}
	defer st.close()

	a := &app{Store: (*model.Store)(st), Config: config{TelegramBotToken: "123:test-token"}}
	now := time.Now()
	initData := signTelegramInitData("123:test-token", map[string]string{
		"auth_date": strconv.FormatInt(now.Unix(), 10),
		"user":      `{"id":987654321,"first_name":"Мария"}`,
	})

	first, err := a.Authenticate(t.Context(), model.AuthRequest{InitData: initData})
	if err != nil {
		t.Fatalf("Authenticate without profile: %v", err)
	}
	if !first.ProfileRequired {
		t.Fatal("ожидался profileRequired")
	}
	if first.SessionToken != "" {
		t.Fatal("без анкеты сессия не должна создаваться")
	}

	second, err := a.Authenticate(t.Context(), model.AuthRequest{InitData: initData, Sex: 2, BirthDate: "1990-01-15"})
	if err != nil {
		t.Fatalf("Authenticate with profile: %v", err)
	}
	if second.ProfileRequired || second.SessionToken == "" {
		t.Fatalf("ожидалась сессия после анкеты: %+v", second)
	}
	if second.Sex != 2 || second.Age < 30 {
		t.Fatalf("профиль не применён: %+v", second)
	}

	third, err := a.Authenticate(t.Context(), model.AuthRequest{InitData: initData})
	if err != nil {
		t.Fatalf("Authenticate with saved profile: %v", err)
	}
	if third.ProfileRequired || third.SessionToken == "" {
		t.Fatalf("сохранённая анкета не применена: %+v", third)
	}
}
