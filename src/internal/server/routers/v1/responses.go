package v1

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/G2048/SyncServer/src/pkg/server"
)

// func SendStatusCode(f server.HttpHandler) {
func SendStatusCode(w http.ResponseWriter, httpErr *server.StatusHttpError) {
	resp := Response[struct{}]{}
	statusCode := 200

	// HINT: Write response details - payload
	_, err := w.Write(server.Marshall(resp))
	if err != nil {
		statusCode = 500
		slog.Error(err.Error())
	}
	// HINT: Write only http statusCode
	w.WriteHeader(statusCode)
}

type Request[T any] struct {
	Details T      `json:"details,omitempty"`
	Payload []byte `json:"payload"`
}

func (r Request[T]) String() string {
	s, err := json.Marshal(r)
	if err != nil {
		slog.Error(err.Error())
	}
	return string(s)
}

type Response[T any] struct {
	SubResponse T               `json:"response"`
	Details     json.RawMessage `json:"details,omitempty"`
}

func NewResponse[T any](sub T) *Response[T] {
	return &Response[T]{
		SubResponse: sub,
	}
}

func readPayload(w http.ResponseWriter, r *http.Request) ([]byte, *server.StatusHttpError) {
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error(err.Error())
		return nil, server.NewStatusInternalServerError(fmt.Sprintf("Cannot read payload: %s", err.Error()))
	}
	// err = json.Unmarshal(payload, req)
	return payload, nil
}

// 1. Проверка на вхождение соответсвующих данных - 4хх
// 2. Ошибки во время выполнения бизнес-функции - 5хх
// func checkPayload[T any](req *Request[T], resp *Response[json.RawMessage], payload []byte) (*Request[T], *Response[json.RawMessage]) {
// 	var err error
//
// 	// req := SaveFileRequest{}
// 	err = json.Unmarshal(payload, req)
// 	if err != nil {
// 		// resp.Detail = HttpError(payload, req)
// 		http422 := server.NewStatusUnprocessableEntity("Cannot Unmarhsal payload", string(payload), req.String())
// 		resp.Detail, err = http422.Marshal()
// 		if err != nil {
// 			http500 := server.NewStatusInternalServerError("Cannot Unmarhsal 422")
// 			resp.Detail, err = http500.Marshal()
// 			if err != nil {
// 				panic(err)
// 			}
// 		}
// 	} else {
// 		resp.Detail = json.RawMessage(payload)
// 	}
// 	return req, resp
// }
