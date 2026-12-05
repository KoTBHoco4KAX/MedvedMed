package model

type StepSpec struct {
	ID            string
	Label         string
	Question      string
	Options       []string
	AllowFreeText bool
}
