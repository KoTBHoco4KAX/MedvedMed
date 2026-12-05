package app

import "net/http"

// handleHealth используется Docker healthcheck: не требует авторизации.
func (a *app) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSONError(w, http.StatusMethodNotAllowed, "используйте GET /api/health")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
