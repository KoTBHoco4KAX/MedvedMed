package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"medved-triage/internal/handler"
	"medved-triage/internal/model"
	"medved-triage/internal/web"
)

type app model.App // структура объявлена в internal/model

// Run загружает конфигурацию, поднимает HTTP-сервер и ждёт SIGINT/SIGTERM.
// Это единственная точка входа пакета: детали HTTP и FSM остаются внутри.
func Run() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("godotenv: %v — работаю с переменными окружения", err)
	}

	cfg := loadConfig()

	db, err := openStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("МедВед: БД: %v", err)
	}
	defer func() {
		if err := db.close(); err != nil {
			log.Printf("МедВед: закрыть БД: %v", err)
		}
	}()

	a := &app{
		Config:  cfg,
		Store:   (*model.Store)(db),
		Client:  &http.Client{Timeout: 10 * time.Second},
		LLM:     &http.Client{Timeout: llmTimeout},
		Static:  web.SPAHandler(cfg.StaticDir),
		Started: time.Now(),
	}

	mux := handler.New(a).Mux(a.Static)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           web.LogRequests(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("МедВед: сервер слушает http://127.0.0.1:%s (DEV_MODE=%t, БД: %s, статика: %s, public: %s)",
			cfg.Port, cfg.DevMode, cfg.DBPath, cfg.StaticDir, cfg.PublicURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("сервер остановлен: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("завершение: %v", err)
	}
	log.Println("МедВед: сервер остановлен")
}
func (a *app) repo() *store {
	return (*store)(a.Store)
}