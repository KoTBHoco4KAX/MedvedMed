package app

import (
	"net/http"
	"net/http/httptest"

	"medved-triage/internal/handler"
	"medved-triage/internal/model"
)

func serveHTTP(a *app, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.New(a).Mux(http.NotFoundHandler()).ServeHTTP(recorder, request)
	return recorder
}
func newTestApp(st *store) *app {
	return &app{Store: (*model.Store)(st)}
}
