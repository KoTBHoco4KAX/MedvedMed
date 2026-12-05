package model

import "time"

type ConsultationRecord struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Card      FinalCard `json:"card"`
	Answers   []QAPair  `json:"answers"`
}
