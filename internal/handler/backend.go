package handler

import (
	"context"

	"medved-triage/internal/model"
)

// Backend — контракт HTTP-слоя с приложением.
type Backend interface {
	Authenticate(ctx context.Context, token string) (model.AuthResponse, error)
	CurrentUser(token string) (model.MeResponse, error)
	ChatState(token string) (model.ChatState, error)
	ChatAnswer(ctx context.Context, token, answer string) (model.ChatState, error)
	ChatBack(token string) (model.ChatState, error)
	ChatReset(token string) (model.ChatState, error)
	History(token string) ([]model.ConsultationRecord, error)
}
