package model

import (
	"net/http"
	"time"
)

type App struct {
	Config  Config
	Store   *Store
	LLM     *http.Client // DeepSeek, 20 c
	Static  http.Handler
	Started time.Time
}
