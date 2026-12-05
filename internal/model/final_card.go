package model

// FinalCard — итоговая карточка рекомендаций.
type FinalCard struct {
	Specialty       string `json:"specialty"`
	Urgency         string `json:"urgency"`
	Place           string `json:"place"`
	Reasoning       string `json:"reasoning"`
	PaymentNote     string `json:"paymentNote"`
	PreparationTips string `json:"preparationTips"`
}
