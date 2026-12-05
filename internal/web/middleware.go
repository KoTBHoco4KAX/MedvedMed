package web

import (
	"log"
	"net/http"
	"time"

	"medved-triage/internal/model"
)

// logRequests логирует только метод, путь и статус: без query (в нём токен) и без ПДн.
func LogRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, Status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.Status, time.Since(start).Round(time.Millisecond))
	})
}

type statusRecorder = model.StatusRecorder
