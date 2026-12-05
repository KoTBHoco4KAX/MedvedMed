package handler

import "net/http"

func (h *Handler) auth(w http.ResponseWriter, r *http.Request) { h.backend.Auth(w, r) }
