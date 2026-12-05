package handler

import "net/http"

// Backend — контракт HTTP-слоя с приложением.
type Backend interface {
	Auth(http.ResponseWriter, *http.Request)
	Me(http.ResponseWriter, *http.Request)
	ChatState(http.ResponseWriter, *http.Request)
	ChatAnswer(http.ResponseWriter, *http.Request)
	ChatBack(http.ResponseWriter, *http.Request)
	ChatReset(http.ResponseWriter, *http.Request)
	History(http.ResponseWriter, *http.Request)
}
