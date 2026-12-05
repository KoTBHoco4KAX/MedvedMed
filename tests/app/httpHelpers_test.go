package app

import (
	"net/http"
	"net/http/httptest"

	"medved-triage/internal/handler"
)

func serveHTTP(a *app, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.New(a).Mux(http.NotFoundHandler()).ServeHTTP(recorder, request)
	return recorder
}
