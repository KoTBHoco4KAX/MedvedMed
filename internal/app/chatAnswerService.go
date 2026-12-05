package app

import (
	"context"

	"medved-triage/internal/model"
)

func (a *app) ChatAnswer(ctx context.Context, token, answer string) (model.ChatState, error) {
	sess, err := a.requireSession(token)
	if err != nil {
		return model.ChatState{}, err
	}
	return a.answer(ctx, sess, answer)
}
