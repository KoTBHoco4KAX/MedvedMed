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
	return (*model.Session)(s).LastCard()
}

func randomToken(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
