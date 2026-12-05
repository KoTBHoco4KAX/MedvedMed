package app

import "net/http"

// Экспортированные точки входа для internal/handler.
// Реализация HTTP-деталей остаётся в app; handler отвечает за маршрутизацию.
func (a *app) Health(w http.ResponseWriter, r *http.Request)     { a.handleHealth(w, r) }
func (a *app) Auth(w http.ResponseWriter, r *http.Request)       { a.handleAuth(w, r) }
func (a *app) Me(w http.ResponseWriter, r *http.Request)         { a.handleMe(w, r) }
func (a *app) ChatState(w http.ResponseWriter, r *http.Request)  { a.handleChatState(w, r) }
func (a *app) ChatAnswer(w http.ResponseWriter, r *http.Request) { a.handleChatAnswer(w, r) }
func (a *app) ChatBack(w http.ResponseWriter, r *http.Request)   { a.handleChatBack(w, r) }
func (a *app) ChatReset(w http.ResponseWriter, r *http.Request)  { a.handleChatReset(w, r) }
func (a *app) History(w http.ResponseWriter, r *http.Request)    { a.handleHistory(w, r) }
