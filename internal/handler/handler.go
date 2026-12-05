package handler

import "medved-triage/internal/model"

// Handler — именованный тип поверх model.Handler: HTTP-методы остаются здесь.
type Handler model.Handler

func New(backend model.Backend) *Handler {
	return &Handler{Backend: backend}
}
