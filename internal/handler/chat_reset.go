package handler

import "net/http"

func (h *Handler) chatReset(w http.ResponseWriter, r *http.Request) { h.backend.ChatReset(w, r) }
