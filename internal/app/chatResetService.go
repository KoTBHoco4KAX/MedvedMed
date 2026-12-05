package app

import "medved-triage/internal/model"

func (a *app) ChatReset(token string) (model.ChatState, error) {
	sess, err := a.requireSession(token)
	if err != nil {
		return model.ChatState{}, err
	}
	return a.reset(sess)
}
