package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type Response[T any] struct {
	Details    T      `json:",embed"`
	StatusCode int    `json:"-"`
	ErrorMsg   string `json:"error,omitempty"`
}

func NewResponse[T any](statusCode int, detail T) *Response[T] {
	return &Response[T]{detail, statusCode, ""}
}
func (e Response[T]) String() string {
	return fmt.Sprintf(`{"status_code": "%d","error": "%s"}`, e.StatusCode, e.ErrorMsg)
}
func (e Response[T]) Error() string {
	return e.String()
}
func (e Response[T]) Marshal() ([]byte, error) {
	// body, err := json.Marshal(e.Details)
	return json.Marshal(e.Details)
}
func NewStatusUnprocessableEntity(err, recived, expected string) *Response[any] {
	return &Response[any]{
		StatusCode: http.StatusUnprocessableEntity,
		ErrorMsg:   err,
		Details: struct {
			Received string          `json:"received"`
			Expected json.RawMessage `json:"expected"`
		}{recived, json.RawMessage(expected)},
	}
}

// Expecting statusCode
//
// Serializing a expeting struct{} Response
func WriteResponse[Resp any](w http.ResponseWriter, statusCode int, resp Resp) {
	var httpErr *Response[Resp]
	var err error

	// Serialize Response
	slog.Debug(fmt.Sprintf("%#+v", resp))

	body, err := json.Marshal(resp)
	if err != nil {
		slog.Error(err.Error())
		httpErr = NewStatusInternalServerError[Resp](err.Error())
	}

	_, err = w.Write(body)
	if err != nil {
		slog.Error(err.Error())
		httpErr = NewStatusInternalServerError[Resp](err.Error())
		statusCode = httpErr.StatusCode
	}
	// Last block
	w.WriteHeader(statusCode)
}
