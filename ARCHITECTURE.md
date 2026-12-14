# Архитектура МедВеда

## Структура

```text
.
├── cmd/medved/main.go          # тонкая точка входа: go run ./cmd/medved
├── internal/
│   ├── config/                 # чтение .env, PUBLIC_URL, TUNA_DOMAIN
│   ├── model/                  # доменные структуры и DTO API
│   ├── handler/                # HTTP-маршруты и контракт Backend
│   ├── web/                    # HTTP-адаптеры: статика и логирование
│   └── app/
│       ├── app.go              # composition root: БД, HTTP-сервер, запуск
│       ├── session.go          # модель сессии и сообщений
│       ├── store.go            # SQLite: сессии и консультации
│       ├── fsm.go              # опросник, шаги, переходы
│       ├── emergency.go        # красные флаги и их правила
│       ├── llm.go              # DeepSeek/локальная карточка
│       ├── clarification.go    # AI-уточняющий вопрос
│       ├── authService.go      # проверка Telegram initData и анкета
│       ├── authService.go      # авторизация
│       ├── meService.go        # профиль пользователя
│       ├── sessionService.go   # загрузка сессии
│       ├── chatStateService.go # состояние опроса
│       ├── chatAnswerService.go# ответ пользователя
│       ├── chatBackService.go  # возврат назад
│       ├── chatResetService.go # сброс
│       └── historyService.go   # история
├── tests/app/                  # тесты приложения отдельно от production-кода
├── tests/config/               # тесты конфигурации отдельно от production-кода
├── frontend/src/
│   ├── components/
│   │   ├── chat/               # Composer, MessageBubble
│   │   ├── layout/             # Header, прогресс
│   │   ├── modals/             # карта тела, экстренная памятка
│   │   └── result/             # ResultCard, HistoryPanel, EmergencyCard
│   ├── lib/                    # форматирование/эмодзи
│   ├── api.ts
│   └── types.ts
├── scripts/
├── Dockerfile
└── docker-compose.yml
```

## Принципы

- **SRP.** Конфигурация, HTTP-адаптеры, хранение, FSM, LLM и red flags разнесены по отдельным файлам/пакетам; компоненты интерфейса сгруппированы по роли.
- **OCP.** Новые red flags добавляются в реестр правил и `optionRedFlags`, новые шаги — в `stepsFor`/`stepSpec`, а не в обработчики HTTP.
- **DIP.** `Run()` — composition root; `internal/handler` зависит только от интерфейса `Backend`, а `app` реализует его. `internal/web` зависит только от `net/http`.
- **ISP.** `internal/web` предоставляет только нужные адаптеры (`SPAHandler`, `LogRequests`), не весь HTTP-слой.
- **Модульный монолит.** FSM, red flags и карточка пока живут в одном пакете `internal/app`: у них общая транзакционная модель сессии и активные циклические зависимости. Следующий безопасный шаг — выделить `domain`-типы и затем `store`, `emergency`, `llm` в отдельные пакеты.

## Запуск

```powershell
go run ./cmd/medved
```

Точка входа осталась прежней; `Dockerfile` собирает корневой пакет и копирует `internal/`.
