package model

import "context"

// Backend — контракт HTTP-слоя с приложением.
type Backend interface {
	Authenticate(ctx context.Context, request AuthRequest) (AuthResponse, error)
	CurrentUser(token string) (MeResponse, error)
	ChatState(token string) (ChatState, error)
	ChatAnswer(ctx context.Context, token, answer string) (ChatState, error)
	ChatBack(token string) (ChatState, error)
	ChatReset(token string) (ChatState, error)
	History(token string) ([]ConsultationRecord, error)
}
