package model

type AuthResponse struct {
	SessionToken string `json:"sessionToken"`
	FirstName    string `json:"firstName"`
	Age          int    `json:"age"`
	Sex          int    `json:"sex"`
	PublicURL    string `json:"publicUrl,omitempty"`
}
