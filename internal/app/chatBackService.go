package app

import "medved-triage/internal/model"

func (a *app) ChatBack(token string) (model.ChatState, error) {
	sess, err := a.requireSession(token)
	if err != nil {
		return model.ChatState{}, err
	}
	return a.back(sess)
}
