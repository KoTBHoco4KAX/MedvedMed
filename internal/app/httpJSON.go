package app

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func writeAPIError(w http.ResponseWriter, err error) {
	var apiErr *apiError
	if errors.As(err, &apiErr) {
		writeJSONError(w, apiErr.Status, apiErr.Message)
		return
	}
	log.Printf("internal: %v", err)
	writeJSONError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}
