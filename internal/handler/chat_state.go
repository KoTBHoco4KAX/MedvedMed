package handler

import "net/http"

func (h *Handler) chatState(w http.ResponseWriter, r *http.Request) { h.backend.ChatState(w, r) }
