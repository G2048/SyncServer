package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/G2048/SyncServer/src/version"
)

type HttpHandler = func(http.ResponseWriter, *http.Request)
type Response []byte

func (r Response) Marshall() []byte {
	b, err := json.Marshal(r)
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
func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(211)
	_, err := w.Write(Response(`{"status": "ok"}`))
	if err != nil {
		slog.Error(err.Error())
	}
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
	infoResp, err := info.Marshal()
	if err != nil {
		slog.Error(err.Error())
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	_, err = w.Write(infoResp)
	if err != nil {
		slog.Error(err.Error())
	}
	w.WriteHeader(200)
}
