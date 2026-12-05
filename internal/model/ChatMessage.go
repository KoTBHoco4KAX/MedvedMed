package model

import "time"

// ChatMessage — элемент ленты диалога.
type ChatMessage struct {
	Role string     `json:"role"` // bot | user | emergency | card
	Step string     `json:"step"`
	Text string     `json:"text"`
	At   time.Time  `json:"at"`
	Card *FinalCard `json:"card,omitempty"`
}

// NewBotMessage создаёт сообщение бота для шага.
func NewBotMessage(step, text string) ChatMessage {
	return ChatMessage{Role: "bot", Step: step, Text: text, At: time.Now()}
}
