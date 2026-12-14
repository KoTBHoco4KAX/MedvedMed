package model

type Config struct {
	Port             string
	DevMode          bool
	TelegramBotToken string
	StaticDir        string
	DBPath           string
	DeepSeekAPIKey   string
	PublicURL        string
}
