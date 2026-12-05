package app

import (
	"errors"
	"log"
	"net/http"
	"strings"
)

func (a *app) handleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSONError(w, http.StatusMethodNotAllowed, "используйте GET /api/me")
		return
	}

	token := strings.TrimSpace(r.Header.Get("X-Session-Token"))
	if token == "" {
		writeJSONError(w, http.StatusUnauthorized, "Заголовок X-Session-Token не передан.")
		return
	}

	sess, err := a.store.loadSession(token)
	if err != nil {
		if errors.Is(err, errSessionNotFound) {
			writeJSONError(w, http.StatusUnauthorized, "Сессия не найдена или истекла. Авторизуйтесь заново.")
			return
		}
		log.Printf("me: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "не удалось загрузить сессию")
		return
	}

	if a.cfg.DevMode && sess.CoreUserID != devUserID {
		writeJSONError(w, http.StatusUnauthorized, "DEV_MODE: используется тестовый пользователь. Обновите страницу.")
		return
	}

	writeJSON(w, http.StatusOK, meResponse{
		UserID:    sess.CoreUserID,
		FirstName: sess.FirstName,
		Age:       sess.Age,
		Sex:       sess.Sex,
		PublicURL: a.cfg.PublicURL,
		CreatedAt: sess.UpdatedAt,
	})
}
