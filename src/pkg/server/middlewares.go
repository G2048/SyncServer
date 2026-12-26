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
		StatusCode := 201
		w.WriteHeader(StatusCode)

		next(w, r)

		trsp := time.Since(start).Seconds()
		slog.Info(fmt.Sprintf(
			"%f %s - %s %s %s %d",
			trsp, r.RemoteAddr, r.Method, r.Proto, r.RequestURI, StatusCode,
		))
	}
}

func HeaderMiddleware(next HttpHandler) HttpHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		trsp := time.Since(start).Seconds()
		w.Header().Add("X-Response-Time", fmt.Sprintf("%f", trsp))
	}
}
