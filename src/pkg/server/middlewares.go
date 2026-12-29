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
		rw := OnceWrapperNewResponseWriter(w)
		next(rw, r)

		trsp := time.Since(start).String()
		slog.Info(fmt.Sprintf(
			"%s %s - %s %s %s %d",
			trsp, r.RemoteAddr, r.Method, r.Proto, r.RequestURI, rw.StatusCode,
		))
	}
}

func HeaderMiddleware(next HttpHandler) HttpHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := OnceWrapperNewResponseWriter(w)
		next(rw, r)

		rw.Headers["X-Response-Time"] = time.Since(start).String()
		// rw.StatusCode = 212
		slog.Debug(fmt.Sprintf("StatusCode from Middleware: %d", rw.StatusCode))
	}
}
