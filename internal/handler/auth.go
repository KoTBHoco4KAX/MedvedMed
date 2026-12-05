package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"medved-triage/internal/model"
)

func (h *Handler) auth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "используйте POST /api/auth"})
		return
	}

	var payload model.AuthRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&payload); err != nil && !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": `тело запроса должно быть JSON вида {"token": "..."}`})
		return
	}

	response, err := h.Backend.Authenticate(r.Context(), payload.Token)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}
