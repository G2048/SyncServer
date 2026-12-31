package server

import (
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
			var resp *Response[Test500Response]
			resp = NewResponse[Test500Response](212, Test500Response{"success"})
			//...
			err = errors.New("Something wrong...")
			if err != nil {
				slog.Error(err.Error())
				resp = NewStatusInternalServerError[Test500Response](err.Error())
				resp.Details = Test500Response{"fail"}
			}
			resp.WriteResponse(w)
		},
	}
}

type RequestValidator interface {
	Change(value bool)
	Changed() bool
}
type RequestValidate struct {
	changed bool `json:"-"`
}

func (r *RequestValidate) Change(value bool) {
	r.changed = value
}

func (r RequestValidate) Changed() bool {
	return r.changed
}

type TestPutRequest struct {
	RequestValidate
	Name string
	Id   int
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

			resp := NewResponse(201, TestPutResponse{})
			err = resp.ValidationRequest(r.Body, &TestPutRequest{})
			if err != nil {
				if resp.StatusCode == 422 {
					rec, err := io.ReadAll(r.Body)
					if err != nil {
						slog.Error(err.Error())
					} else {
						NewStatusUnprocessableEntity(err.Error(), rec, &TestPutRequest{}).WriteResponse(w)
					}
				} else {
					slog.Warn("WROTE NON VALID JSON!")
					resp.WriteResponse(w)
				}
				return
			}

			// resp := ValidationRequest(r.Body, 201, &TestPutRequest{})
			// resp.WriteResponse(w)
			// err, statusCode := ValidationJson(r.Body, &TestPutRequest{})
			// 			if err != nil {
			// 				NewResponse(statusCode)
			//
			// 				resp.WriteResponse(w)
			// 				return
			// 			}

			// if err != nil {
			// 	slog.Error(err.Error())
			// 	resp.WriteResponse(w)
			// 	return
			// }

			//...

			if err != nil {
				slog.Error(err.Error())
				resp = NewStatusInternalServerError[TestPutResponse](err.Error())
				resp.Details = TestPutResponse{"fail"}
			}
			resp.WriteResponse(w)
		},
	}
}
