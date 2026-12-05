package handler

import "net/http"

func (h *Handler) chatBack(w http.ResponseWriter, r *http.Request) { h.backend.ChatBack(w, r) }
