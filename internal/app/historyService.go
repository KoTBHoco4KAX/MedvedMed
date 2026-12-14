package app

import "medved-triage/internal/model"

func (a *app) History(token string) ([]model.ConsultationRecord, error) {
	sess, err := a.requireSession(token)
	if err != nil {
		return nil, err
	}
	return a.repo().listConsultations(sess.TelegramUserID, 50)
}
