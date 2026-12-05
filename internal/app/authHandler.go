package app

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

func (a *app) handleAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSONError(w, http.StatusMethodNotAllowed, "используйте POST /api/auth")
		return
	}

	var payload authRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&payload); err != nil && !errors.Is(err, io.EOF) {
		writeJSONError(w, http.StatusBadRequest, `тело запроса должно быть JSON вида {"token": "..."}`)
		return
	}

	token := strings.TrimSpace(payload.Token)

	// В DEV_MODE всегда работаем с моковым пользователем, даже если в URL
	// остался реальный token MAX.
	if a.cfg.DevMode {
		a.issueSession(w, devUserID, devUserName, devUserAge, devUserSex)
		return
	}

	if token == "" {
		writeJSONError(w, http.StatusUnauthorized, "Токен не передан. Откройте сервис через бота в MAX.")
		return
	}

	user, err := a.fetchCoreUser(r.Context(), token)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	age, err := fullAge(user.BirthDate, time.Now())
	if err != nil {
		log.Printf("auth: %v", err)
		writeJSONError(w, http.StatusBadGateway, "Core вернул некорректную дату рождения")
		return
	}

	a.issueSession(w, user.ID, user.firstName(), age, user.Sex)
}

func (a *app) issueSession(w http.ResponseWriter, coreUserID, firstName string, age, sex int) {
	sess, err := a.store.createSession(coreUserID, firstName, age, sex)
	if err != nil {
		log.Printf("auth: создать сессию: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "не удалось создать сессию")
		return
	}

	writeJSON(w, http.StatusOK, authResponse{
		SessionToken: sess.ID,
		FirstName:    sess.FirstName,
		Age:          sess.Age,
		Sex:          sess.Sex,
		PublicURL:    a.cfg.PublicURL,
	})
}
