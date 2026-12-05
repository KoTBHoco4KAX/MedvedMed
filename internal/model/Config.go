package model

type Config struct {
	Port             string
	DevMode          bool
	CoreURL          string
	CoreServiceToken string
	StaticDir        string
	DBPath           string
	DeepSeekAPIKey   string
	PublicURL        string
}
