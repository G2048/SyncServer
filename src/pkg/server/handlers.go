package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/G2048/SyncServer/src/version"
)

type HttpHandler = func(http.ResponseWriter, *http.Request)

func Marshall[T any](v T) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error(err.Error())
	}
	return b
}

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

type HealthResponse struct {
	Status string `json:"status"`
}

func health(w http.ResponseWriter, r *http.Request) {
	WriteResponse(w, NewResponse(211, HealthResponse{"ok"}))
}

func VersionInfo() Endpoint {
	return Endpoint{
		Path:    "/version",
		Handler: versionInfo,
		Method:  http.MethodGet,
	}
}
func versionInfo(w http.ResponseWriter, r *http.Request) {
	info := version.NewVersionInfo()
	infoResp, _ := info.Marshal()
	WriteResponse(w, NewResponse(200, json.RawMessage(infoResp)))
}
