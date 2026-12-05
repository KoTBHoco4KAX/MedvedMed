package handler

import "net/http"

func (h *Handler) me(w http.ResponseWriter, r *http.Request) { h.backend.Me(w, r) }
