package model

type ConsultationSummary struct {
	FinalCard
	Answers []QAPair `json:"answers"`
}
