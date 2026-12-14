package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"medved-triage/internal/model"
	"medved-triage/internal/telegram"
)

const telegramInitDataMaxAge = 24 * time.Hour

// Authenticate проверяет Telegram.WebApp.initData и создаёт серверную сессию.
// Пол и дата рождения в Telegram отсутствуют — их присылает анкета Mini App.
func (a *app) Authenticate(ctx context.Context, request model.AuthRequest) (model.AuthResponse, error) {
	if a.Config.DevMode {
		return a.createSession(devUserID, devUserName, devUserAge, devUserSex)
	}

	if strings.TrimSpace(a.Config.TelegramBotToken) == "" {
		return model.AuthResponse{}, newAPIError(500, "TELEGRAM_BOT_TOKEN не задан в .env")
	}

	user, err := telegram.ValidateInitData(request.InitData, a.Config.TelegramBotToken, time.Now(), telegramInitDataMaxAge)
	if err != nil {
		return model.AuthResponse{}, newAPIError(401, err.Error())
	}
	telegramID := strconv.FormatInt(user.ID, 10)

	profile, err := a.repo().loadProfile(telegramID)
	if err != nil {
		return model.AuthResponse{}, err
	}

	if request.Sex != 0 || strings.TrimSpace(request.BirthDate) != "" {
		if request.Sex != 1 && request.Sex != 2 {
			return model.AuthResponse{}, newAPIError(400, "Укажите пол: 1 — мужской, 2 — женский.")
		}
		if strings.TrimSpace(request.BirthDate) == "" {
			return model.AuthResponse{}, newAPIError(400, "Укажите дату рождения.")
		}
		if _, err := fullAge(request.BirthDate, time.Now()); err != nil {
			return model.AuthResponse{}, newAPIError(400, err.Error())
		}
		profile = &model.Profile{
			TelegramUserID: telegramID,
			FirstName:      user.FirstName,
			Sex:            request.Sex,
			BirthDate:      request.BirthDate,
			UpdatedAt:      time.Now().UTC(),
		}
		if err := a.repo().saveProfile(*profile); err != nil {
			return model.AuthResponse{}, err
		}
	}

	if profile == nil {
		return model.AuthResponse{
			FirstName:       user.FirstName,
			ProfileRequired: true,
		}, nil
	}

	age, err := fullAge(profile.BirthDate, time.Now())
	if err != nil {
		return model.AuthResponse{}, newAPIError(400, err.Error())
	}
	return a.createSession(telegramID, user.FirstName, age, profile.Sex)
}

func (a *app) createSession(telegramUserID, firstName string, age, sex int) (model.AuthResponse, error) {
	sess, err := a.repo().createSession(telegramUserID, firstName, age, sex)
	if err != nil {
		return model.AuthResponse{}, err
	}
	return model.AuthResponse{
		SessionToken: sess.ID,
		FirstName:    sess.FirstName,
		Age:          sess.Age,
		Sex:          sess.Sex,
		PublicURL:    a.Config.PublicURL,
	}, nil
}
