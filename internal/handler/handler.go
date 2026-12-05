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
	mux.HandleFunc("/api/auth", h.auth)
	mux.HandleFunc("/api/me", h.me)
	mux.HandleFunc("/api/chat/state", h.chatState)
	mux.HandleFunc("/api/chat/answer", h.chatAnswer)
	mux.HandleFunc("/api/chat/back", h.chatBack)
	mux.HandleFunc("/api/chat/reset", h.chatReset)
	mux.HandleFunc("/api/history", h.history)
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
func (h *Handler) auth(w http.ResponseWriter, r *http.Request)       { h.backend.Auth(w, r) }
func (h *Handler) me(w http.ResponseWriter, r *http.Request)         { h.backend.Me(w, r) }
func (h *Handler) chatState(w http.ResponseWriter, r *http.Request)  { h.backend.ChatState(w, r) }
func (h *Handler) chatAnswer(w http.ResponseWriter, r *http.Request) { h.backend.ChatAnswer(w, r) }
func (h *Handler) chatBack(w http.ResponseWriter, r *http.Request)   { h.backend.ChatBack(w, r) }
func (h *Handler) chatReset(w http.ResponseWriter, r *http.Request)  { h.backend.ChatReset(w, r) }
func (h *Handler) history(w http.ResponseWriter, r *http.Request)    { h.backend.History(w, r) }
