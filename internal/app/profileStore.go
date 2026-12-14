package app

import (
	"database/sql"
	"errors"
	"time"

	"medved-triage/internal/model"
)

// loadProfile возвращает анкету по Telegram ID; nil, nil — анкеты ещё нет.
func (s *store) loadProfile(telegramUserID string) (*model.Profile, error) {
	row := s.DB.QueryRow(`
		SELECT telegram_user_id, first_name, sex, birth_date, updated_at
		FROM profiles WHERE telegram_user_id = ?`, telegramUserID)
	var p model.Profile
	var updated string
	err := row.Scan(&p.TelegramUserID, &p.FirstName, &p.Sex, &p.BirthDate, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if t, parseErr := time.Parse(time.RFC3339, updated); parseErr == nil {
		p.UpdatedAt = t
		return &p, nil
	}
	if t, parseErr := time.Parse("2006-01-02 15:04:05.999999999-07:00", updated); parseErr == nil {
		p.UpdatedAt = t
		return &p, nil
	}
	p.UpdatedAt = time.Now().UTC()
	return &p, nil
}

func (s *store) saveProfile(p model.Profile) error {
	_, err := s.DB.Exec(`
		INSERT INTO profiles (telegram_user_id, first_name, sex, birth_date, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(telegram_user_id) DO UPDATE SET
			first_name = excluded.first_name,
			sex = excluded.sex,
			birth_date = excluded.birth_date,
			updated_at = excluded.updated_at`,
		p.TelegramUserID, p.FirstName, p.Sex, p.BirthDate, formatStoredTime(time.Now()),
	)
	return err
}
