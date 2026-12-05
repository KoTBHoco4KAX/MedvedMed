package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"medved-triage/internal/model"
)

func (h *Handler) chatAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "используйте POST /api/chat/answer"})
		return
	}

	var payload model.AnswerRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&payload); err != nil && !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": `тело запроса должно быть JSON вида {"answer": "..."}`})
		return
	}

	state, err := h.Backend.ChatAnswer(r.Context(), strings.TrimSpace(r.Header.Get("X-Session-Token")), payload.Answer)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}
