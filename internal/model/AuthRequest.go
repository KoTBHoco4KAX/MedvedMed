package model

type AuthRequest struct {
	InitData  string `json:"initData"`
	Sex       int    `json:"sex,omitempty"`
	BirthDate string `json:"birthDate,omitempty"`
}
