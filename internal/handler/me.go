package handler

import (
	"net/http"
	"strings"
)

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "используйте GET /api/me"})
		return
	}

	response, err := h.Backend.CurrentUser(strings.TrimSpace(r.Header.Get("X-Session-Token")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}
