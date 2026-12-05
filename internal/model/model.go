package model

import "time"

// FinalCard — итоговая карточка рекомендаций.
type FinalCard struct {
	Specialty       string `json:"specialty"`
	Urgency         string `json:"urgency"`
	Place           string `json:"place"`
	Reasoning       string `json:"reasoning"`
	PaymentNote     string `json:"paymentNote"`
	PreparationTips string `json:"preparationTips"`
}

// Progress — «шаг X из Y» с учётом условных шагов.
type Progress struct {
	Current int `json:"current"`
	Total   int `json:"total"`
}

// ChatMessage — элемент ленты диалога.
type ChatMessage struct {
	Role string     `json:"role"` // bot | user | emergency | card
	Step string     `json:"step"`
	Text string     `json:"text"`
	At   time.Time  `json:"at"`
	Card *FinalCard `json:"card,omitempty"`
}

// ChatState — ответ всех /api/chat/* эндпоинтов.
type ChatState struct {
	SessionToken         string        `json:"sessionToken"`
	FirstName            string        `json:"firstName"`
	Age                  int           `json:"age"`
	Sex                  int           `json:"sex"`
	Step                 string        `json:"step"`
	Question             string        `json:"question"`
	Options              []string      `json:"options"`
	AllowFreeText        bool          `json:"allowFreeText"`
	CanGoBack            bool          `json:"canGoBack"`
	Progress             Progress      `json:"progress"`
	Messages             []ChatMessage `json:"messages"`
	IsEmergency          bool          `json:"isEmergency"`
	EmergencyReason      string        `json:"emergencyReason,omitempty"`
	EmergencyInstruction string        `json:"emergencyInstruction,omitempty"`
	IsChild              bool          `json:"isChild"`
	ChildAge             string        `json:"childAge,omitempty"`
	Completed            bool          `json:"completed"`
	Card                 *FinalCard    `json:"card,omitempty"`
}

type AuthRequest struct {
	Token string `json:"token"`
}

type AuthResponse struct {
	SessionToken string `json:"sessionToken"`
	FirstName    string `json:"firstName"`
	Age          int    `json:"age"`
	Sex          int    `json:"sex"`
	PublicURL    string `json:"publicUrl,omitempty"`
}

type MeResponse struct {
	UserID    string    `json:"_id"`
	FirstName string    `json:"firstName"`
	Age       int       `json:"age"`
	Sex       int       `json:"sex"`
	PublicURL string    `json:"publicUrl,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type AnswerRequest struct {
	Answer string `json:"answer"`
}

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

type QAPair struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type ConsultationSummary struct {
	FinalCard
	Answers []QAPair `json:"answers"`
}

type ConsultationRecord struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Card      FinalCard `json:"card"`
	Answers   []QAPair  `json:"answers"`
}
