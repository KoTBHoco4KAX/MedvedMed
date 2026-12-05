package model

import "strings"

// CoreUser — подмножество ответа Core.
type CoreUser struct {
	ID        string `json:"_id"`
	BirthDate string `json:"birthDate"`
	Sex       int    `json:"sex"`
	FullName  struct {
		FirstName string `json:"firstName"`
	} `json:"full_name"`
	FullNameCamel struct {
		FirstName string `json:"firstName"`
	} `json:"fullName"`
}

func (u *CoreUser) FirstName() string {
	if name := strings.TrimSpace(u.FullName.FirstName); name != "" {
		return name
	}
	return strings.TrimSpace(u.FullNameCamel.FirstName)
}
