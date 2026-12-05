package model

// Progress — «шаг X из Y» с учётом условных шагов.
type Progress struct {
	Current int `json:"current"`
	Total   int `json:"total"`
}
