package handler

import "net/http"

func (h *Handler) history(w http.ResponseWriter, r *http.Request) { h.backend.History(w, r) }
