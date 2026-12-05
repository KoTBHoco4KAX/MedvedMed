package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("handler: writeJSON: %v", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	var statusErr interface{ HTTPStatus() int }
	if errors.As(err, &statusErr) {
		writeJSON(w, statusErr.HTTPStatus(), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "внутренняя ошибка сервера"})
}
