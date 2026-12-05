package model

import (
	"net/http"
	"time"
)

type App struct {
	Config  Config
	Store   *Store
	Client  *http.Client // Core API, 10 c
	LLM     *http.Client // DeepSeek, 20 c
	Static  http.Handler
	Started time.Time
}
