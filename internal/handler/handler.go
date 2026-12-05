package handler

import "net/http"

// Backend — контракт HTTP-слоя с приложением.
// Handler не знает, как устроены store/FSM/LLM, и не создаёт их сам.
type Backend interface {
	Auth(http.ResponseWriter, *http.Request)
	Me(http.ResponseWriter, *http.Request)
	ChatState(http.ResponseWriter, *http.Request)
	ChatAnswer(http.ResponseWriter, *http.Request)
	ChatBack(http.ResponseWriter, *http.Request)
	ChatReset(http.ResponseWriter, *http.Request)
	History(http.ResponseWriter, *http.Request)
}

type Handler struct {
	backend Backend
}

func New(backend Backend) *Handler {
	return &Handler{backend: backend}
}

// Mux собирает маршруты API и SPA-fallback.
func (h *Handler) Mux(static http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", h.health)
	mux.HandleFunc("/api/auth", h.backend.Auth)
	mux.HandleFunc("/api/me", h.backend.Me)
	mux.HandleFunc("/api/chat/state", h.backend.ChatState)
	mux.HandleFunc("/api/chat/answer", h.backend.ChatAnswer)
	mux.HandleFunc("/api/chat/back", h.backend.ChatBack)
	mux.HandleFunc("/api/chat/reset", h.backend.ChatReset)
	mux.HandleFunc("/api/history", h.backend.History)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"неизвестный метод API"}`))
	})
	mux.Handle("/", static)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte(`{"error":"используйте GET /api/health"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
