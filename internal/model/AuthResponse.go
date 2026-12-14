package model

type AuthResponse struct {
	SessionToken    string `json:"sessionToken,omitempty"`
	FirstName       string `json:"firstName"`
	Age             int    `json:"age"`
	Sex             int    `json:"sex"`
	PublicURL       string `json:"publicUrl,omitempty"`
	ProfileRequired bool   `json:"profileRequired,omitempty"`
}
