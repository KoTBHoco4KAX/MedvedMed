# Техническая спецификация: МедВед.Код2 (Триаж-бот)

## Стек
- Backend: Go (стандартный `net/http`, порт из `.env` `PORT=8080`). Отдает API (`/api/*`) и собранную статику фронтенда из `./frontend/dist`.
- Frontend: React + TypeScript + Vite + Tailwind CSS (в папке `./frontend`).
- База данных: SQLite (`modernc.org/sqlite`, режим WAL).
- AI: DeepSeek API (`deepseek-chat`, JSON-режим).

## Интеграция с Telegram Mini App
1. Приложение открывается внутри Telegram Mini App (iframe Telegram). Заголовок `X-Frame-Options` не выставляется.
2. Фронтенд подключает `https://telegram.org/js/telegram-web-app.js` и читает `Telegram.WebApp.initData`.
3. `POST /api/auth` принимает JSON `{ "initData": "...", "sex": 1|2, "birthDate": "YYYY-MM-DD" }`.
4. Бэкенд проверяет подпись `initData` токеном `TELEGRAM_BOT_TOKEN`:
   - `secret = HMAC-SHA256(key="WebAppData", message=bot_token)`;
   - `hash = HMAC-SHA256(key=secret, message=data_check_string)`;
   - `data_check_string` — все поля, кроме `hash`, отсортированные и склеенные через `\n`.
5. Telegram передаёт в `initData.user` только `id`, имя, username, язык и premium-статус. Пол и дата рождения там отсутствуют, поэтому:
   - если у пользователя ещё нет анкеты, сервер возвращает `profileRequired: true`;
   - Mini App показывает форму пола и даты рождения;
   - после отправки анкеты сервер сохраняет её в `profiles` и только затем создаёт сессию.
6. В сессии хранятся Telegram ID, `firstName`, вычисленный возраст, пол и ответы опроса. ФИО целиком, СНИЛС, ОМС и телефон не сохраняются.
7. Сервер возвращает `sessionToken`; фронтенд передаёт его в заголовке `X-Session-Token`. Cookie не используется.