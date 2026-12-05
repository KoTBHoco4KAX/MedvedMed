package app

import (
	"errors"
	"log"
	"net/http"
	"strings"
)

// requireSession достаёт сессию по X-Session-Token или сразу отвечает 401.
func (a *app) requireSession(w http.ResponseWriter, r *http.Request) (*chatSession, bool) {
	token := strings.TrimSpace(r.Header.Get("X-Session-Token"))
	if token == "" {
		writeJSONError(w, http.StatusUnauthorized, "Заголовок X-Session-Token не передан.")
		return nil, false
	}

	sess, err := a.store.loadSession(token)
	if err != nil {
		if errors.Is(err, errSessionNotFound) {
			writeJSONError(w, http.StatusUnauthorized, "Сессия не найдена или истекла. Авторизуйтесь заново.")
			return nil, false
		}
		log.Printf("chat: загрузить сессию: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "Не удалось загрузить сессию.")
		return nil, false
	}

	if a.cfg.DevMode && sess.CoreUserID != devUserID {
		writeJSONError(w, http.StatusUnauthorized, "DEV_MODE: используется тестовый пользователь. Обновите страницу.")
		return nil, false
	}

	if !sess.IsEmergency {
		if _, ok := findStep(sess.steps(), sess.CurrentStep); !ok {
			log.Printf("chat: сессия на устаревшем шаге %q — опрос сброшен", sess.CurrentStep)
			initSession(sess)
			if err := a.store.saveSession(sess); err != nil {
				log.Printf("chat: сбросить устаревшую сессию: %v", err)
				writeJSONError(w, http.StatusInternalServerError, "Не удалось загрузить сессию.")
				return nil, false
			}
		}
	}

	return sess, true
}
