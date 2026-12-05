package app

import "medved-triage/internal/model"

func (a *app) ChatState(token string) (model.ChatState, error) {
	sess, err := a.requireSession(token)
	if err != nil {
		return model.ChatState{}, err
	}
	if len(sess.Messages) == 0 {
		initSession(sess)
		if err := a.repo().saveSession(sess); err != nil {
			return model.ChatState{}, err
		}
	}
	return sess.state(), nil
}
