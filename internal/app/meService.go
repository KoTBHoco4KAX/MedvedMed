package app

import (
	"strings"

	"medved-triage/internal/model"
)

// CurrentUser возвращает профиль по серверной сессии.
func (a *app) CurrentUser(token string) (model.MeResponse, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return model.MeResponse{}, &apiError{Status: 401, Message: "Заголовок X-Session-Token не передан."}
	}

	sess, err := a.repo().loadSession(token)
	if err != nil {
		return model.MeResponse{}, err
	}
	if a.Config.DevMode && sess.TelegramUserID != devUserID {
		return model.MeResponse{}, &apiError{Status: 401, Message: "DEV_MODE: используется тестовый пользователь. Обновите страницу."}
	}

	return model.MeResponse{
		UserID:    sess.TelegramUserID,
		FirstName: sess.FirstName,
		Age:       sess.Age,
		Sex:       sess.Sex,
		PublicURL: a.Config.PublicURL,
		CreatedAt: sess.UpdatedAt,
	}, nil
}
