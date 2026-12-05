package model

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
