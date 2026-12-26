package server

import (
	"log/slog"
	"net/http"
)

type HttpHandler = func(http.ResponseWriter, *http.Request)
type Response = []byte

type Endpoint struct {
	Path    string
	Method  string
	Handler HttpHandler
}

func Health() Endpoint {
	return Endpoint{
		Path:    "/health",
		Handler: health,
		Method:  http.MethodGet,
	}
}
func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(211)
	_, err := w.Write(Response(`{"status": "ok"}`))
	if err != nil {
		slog.Error(err.Error())
	}
}
