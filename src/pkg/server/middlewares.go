package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Middleware = func(HttpHandler) HttpHandler

func LoggerMiddleware(next HttpHandler) HttpHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		slog.Info(fmt.Sprintf("Time of response: %f", time.Since(start).Seconds()))
	}
}
