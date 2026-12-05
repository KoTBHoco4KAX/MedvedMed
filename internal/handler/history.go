package handler

import (
	"net/http"
	"strings"
)

func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "используйте GET /api/history"})
		return
	}

	items, err := h.Backend.History(strings.TrimSpace(r.Header.Get("X-Session-Token")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
