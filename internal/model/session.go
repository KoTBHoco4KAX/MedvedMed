package model

import "time"

// Session — состояние авторизации и опроса одного пользователя.
type Session struct {
	ID              string
	CoreUserID      string
	FirstName       string
	Age             int
	Sex             int
	CurrentStep     string
	History         []string
	Answers         map[string]string
	Messages        []ChatMessage
	IsEmergency     bool
	EmergencyReason string
	UpdatedAt       time.Time
}

// LastCard возвращает последнюю карточку в ленте сессии.
func (s *Session) LastCard() *FinalCard {
	for i := len(s.Messages) - 1; i >= 0; i-- {
		if s.Messages[i].Role == "card" && s.Messages[i].Card != nil {
			return s.Messages[i].Card
		}
	}
	return nil
}
