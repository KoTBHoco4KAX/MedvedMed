package model

type AIClarification struct {
	Need     bool     `json:"need_clarification"`
	Question string   `json:"question"`
	Options  []string `json:"options"`
}
