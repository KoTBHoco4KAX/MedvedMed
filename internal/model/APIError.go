package model

// APIError — ошибка с HTTP-статусом для transport-слоя.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return e.Message }

func (e *APIError) HTTPStatus() int { return e.Status }
