package server

import (
	"log/slog"
	"net/http"
)

type HttpHandler = func(http.ResponseWriter, *http.Request)
type Response = []byte

type Endpoint struct {
	Path    string
	Handler HttpHandler
}

func Health() Endpoint {
	return Endpoint{
		Path:    "/health",
		Handler: health,
	}
}
func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
	_, err := w.Write(Response(`{"status": "ok"}`))
	if err != nil {
		slog.Error(err.Error())
	}
}
