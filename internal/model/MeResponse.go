package model

import "time"

type MeResponse struct {
	UserID    string    `json:"_id"`
	FirstName string    `json:"firstName"`
	Age       int       `json:"age"`
	Sex       int       `json:"sex"`
	PublicURL string    `json:"publicUrl,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}
