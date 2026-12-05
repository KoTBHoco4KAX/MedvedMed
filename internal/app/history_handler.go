package app

import (
	"log"
	"net/http"
)

func (a *app) handleHistory(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	sess, ok := a.requireSession(w, r)
	if !ok {
		return
	}

	items, err := a.store.listConsultations(sess.CoreUserID, 50)
	if err != nil {
		log.Printf("history: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "Не удалось загрузить историю консультаций.")
		return
	}
	writeJSON(w, http.StatusOK, items)
}
