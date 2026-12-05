package handler

import (
	"net/http"
	"strings"
)

func (h *Handler) chatReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "используйте POST /api/chat/reset"})
		return
	}

	state, err := h.backend.ChatReset(strings.TrimSpace(r.Header.Get("X-Session-Token")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}
