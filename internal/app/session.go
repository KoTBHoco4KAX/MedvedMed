package app

import (
	"crypto/rand"
	"encoding/hex"

	"medved-triage/internal/model"
)

// chatSession — именованный тип поверх model.Session: методы FSM остаются здесь.
type chatSession model.Session

// lastCard возвращает последнюю сгенерированную карточку (шаг result).
func (s *chatSession) lastCard() *finalCard {
	for i := len(s.Messages) - 1; i >= 0; i-- {
		if s.Messages[i].Role == "card" && s.Messages[i].Card != nil {
			return s.Messages[i].Card
		}
	}
	return nil
}

func randomToken(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
