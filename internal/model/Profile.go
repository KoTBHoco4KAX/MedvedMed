package model

import "time"

// Profile — пол и дата рождения, которые пользователь заполняет в Mini App.
type Profile struct {
	TelegramUserID string
	FirstName      string
	Sex            int
	BirthDate      string
	UpdatedAt      time.Time
}
