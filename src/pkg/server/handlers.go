package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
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
	NewResponse(211, HealthResponse{"ok"}).WriteResponse(w)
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
	NewResponse(200, info).WriteResponse(w)
}

type Test500Response struct {
	Status string `json:"status"`
}

func Test500() Endpoint {
	return Endpoint{
		Path:   "/500",
		Method: http.MethodGet,
		Handler: func(w http.ResponseWriter, r *http.Request) {
			var err error
			var resp Responser
			resp = NewResponse[Test500Response](212, Test500Response{"success"})
			//...
			err = errors.New("Something wrong...")
			if err != nil {
				slog.Error(err.Error())
				resp = NewStatusInternalServerError[Test500Response](err.Error(), Test500Response{"fail"})
			}
			resp.WriteResponse(w)
		},
	}
}

type TestPutRequest struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}
type TestPutResponse struct {
	Status string `json:"status"`
}

func TestPut() Endpoint {
	return Endpoint{
		Path:   "/put",
		Method: http.MethodPut,
		Handler: func(w http.ResponseWriter, r *http.Request) {
			var err error
			var req = &TestPutRequest{}
			var resp Responser = NewResponse(201, TestPutResponse{"success"})

			var buf bytes.Buffer
			bodyTee := io.TeeReader(http.MaxBytesReader(w, r.Body, 1<<20), &buf)

			statusCode, err := ValidationJson(bodyTee, req)
			if err != nil {
				resp = NewStatusBadRequest[struct{}](err.Error())
				if statusCode == 422 {
					body, _ := io.ReadAll(bodyTee)
					resp = NewStatusUnprocessableEntity(err.Error(), string(body), req)
				}
				resp.WriteResponse(w)
				return
			}

			// call a buisness func...
			//...

			if err != nil {
				slog.Error(err.Error())
				resp = NewStatusInternalServerError[TestPutResponse](err.Error(), TestPutResponse{"fail"})
			}
			resp.WriteResponse(w)
		},
	}
}
