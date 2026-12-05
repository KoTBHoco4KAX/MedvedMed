package model

type DeepSeekRequest struct {
	Model          string            `json:"model"`
	Messages       []DeepSeekMessage `json:"messages"`
	ResponseFormat map[string]string `json:"response_format"`
	Temperature    float64           `json:"temperature"`
	MaxTokens      int               `json:"max_tokens"`
	Stream         bool              `json:"stream"`
}
