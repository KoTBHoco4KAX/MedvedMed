package app

import (
	"context"
	"strings"
	"time"

	"medved-triage/internal/model"
)

// Authenticate обменивает token MAX на серверную сессию.
func (a *app) Authenticate(ctx context.Context, token string) (model.AuthResponse, error) {
	token = strings.TrimSpace(token)

	if a.cfg.DevMode {
		return a.createSession(devUserID, devUserName, devUserAge, devUserSex)
	}
	if token == "" {
		return model.AuthResponse{}, &apiError{Status: 401, Message: "Токен не передан. Откройте сервис через бота в MAX."}
	}

	user, err := a.fetchCoreUser(ctx, token)
	if err != nil {
		return model.AuthResponse{}, err
	}
	age, err := fullAge(user.BirthDate, time.Now())
	if err != nil {
		return model.AuthResponse{}, &apiError{Status: 502, Message: "Core вернул некорректную дату рождения"}
	}
	return a.createSession(user.ID, user.firstName(), age, user.Sex)
}

func (a *app) createSession(coreUserID, firstName string, age, sex int) (model.AuthResponse, error) {
	sess, err := a.store.createSession(coreUserID, firstName, age, sex)
	if err != nil {
		return model.AuthResponse{}, err
	}
	return model.AuthResponse{
		SessionToken: sess.ID,
		FirstName:    sess.FirstName,
		Age:          sess.Age,
		Sex:          sess.Sex,
		PublicURL:    a.cfg.PublicURL,
	}, nil
}
