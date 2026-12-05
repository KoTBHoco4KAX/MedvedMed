package app

import (
	"log"
	"net/http"
)

func (a *app) handleChatState(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	sess, ok := a.requireSession(w, r)
	if !ok {
		return
	}

	if len(sess.Messages) == 0 {
		initSession(sess)
		if err := a.store.saveSession(sess); err != nil {
			log.Printf("chat: инициализировать ленту: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "Не удалось подготовить опрос.")
			return
		}
	}

	writeJSON(w, http.StatusOK, sess.state())
}
