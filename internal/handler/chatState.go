package handler

import (
	"net/http"
	"strings"
)

func (h *Handler) chatState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "используйте GET /api/chat/state"})
		return
	}

	state, err := h.backend.ChatState(strings.TrimSpace(r.Header.Get("X-Session-Token")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}
