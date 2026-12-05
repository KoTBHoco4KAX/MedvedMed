package app

import (
	"errors"
)

func (a *app) requireSession(token string) (*chatSession, error) {
	if token == "" {
		return nil, &apiError{Status: 401, Message: "Заголовок X-Session-Token не передан."}
	}

	sess, err := a.store.loadSession(token)
	if err != nil {
		if errors.Is(err, errSessionNotFound) {
			return nil, &apiError{Status: 401, Message: "Сессия не найдена или истекла. Авторизуйтесь заново."}
		}
		return nil, err
	}

	if a.cfg.DevMode && sess.CoreUserID != devUserID {
		return nil, &apiError{Status: 401, Message: "DEV_MODE: используется тестовый пользователь. Обновите страницу."}
	}

	if !sess.IsEmergency {
		if _, ok := findStep(sess.steps(), sess.CurrentStep); !ok {
			initSession(sess)
			if err := a.store.saveSession(sess); err != nil {
				return nil, err
			}
		}
	}
	return sess, nil
}
