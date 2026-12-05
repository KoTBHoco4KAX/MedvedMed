package handler

import "net/http"

// Mux собирает маршруты API и SPA-fallback.
func (h *Handler) Mux(static http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", h.health)
	mux.HandleFunc("/api/auth", h.auth)
	mux.HandleFunc("/api/me", h.me)
	mux.HandleFunc("/api/chat/state", h.chatState)
	mux.HandleFunc("/api/chat/answer", h.chatAnswer)
	mux.HandleFunc("/api/chat/back", h.chatBack)
	mux.HandleFunc("/api/chat/reset", h.chatReset)
	mux.HandleFunc("/api/history", h.history)
	mux.HandleFunc("/api/", h.notFound)
	mux.Handle("/", static)
	return mux
}

func (h *Handler) notFound(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"error":"неизвестный метод API"}`))
}
