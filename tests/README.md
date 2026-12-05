# Тесты МедВеда

Тесты лежат отдельно от production-кода в `tests/app` и `tests/config`.

## Почему не просто `go test ./...`

Юнит-тесты проверяют неэкспортированные функции и поля (`stepsFor`, `app`, `chatSession` и т.д.). Go разрешает такие тесты только в том же пакете, что и production-код. Поэтому тесты физически хранятся здесь, а перед запуском копируются в `internal/app`.

## Запуск

Из корня репозитория:

```powershell
.\scripts\test.ps1
```

Скрипт:

1. копирует `tests/app/*_test.go` в `internal/app`, а `tests/config/*_test.go` в `internal/config`;
2. запускает `go test -count=1 ./...`;
3. удаляет временные копии даже при падении тестов.
