package handler

import "net/http"

func (h *Handler) chatAnswer(w http.ResponseWriter, r *http.Request) { h.backend.ChatAnswer(w, r) }
