package handler

type Handler struct {
	backend Backend
}

func New(backend Backend) *Handler {
	return &Handler{backend: backend}
}
