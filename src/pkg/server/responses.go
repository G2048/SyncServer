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

type UnprocessableEntityDetails struct {
	Received string          `json:"received"`
	Expected json.RawMessage `json:"expected"`
}

func NewStatusUnprocessableEntity(err, recived, expected string) *Response[UnprocessableEntityDetails] {
	return &Response[UnprocessableEntityDetails]{
		StatusCode: http.StatusUnprocessableEntity,
		ErrorMsg:   err,
		Details:    UnprocessableEntityDetails{recived, json.RawMessage(expected)},
	}
}

// Expecting statusCode
//
// Serializing a expeting struct{} Response
func WriteResponse[T any](w http.ResponseWriter, resp *Response[T]) {
	var err error

	// Serialize Response
	slog.Debug(fmt.Sprintf("%#+v", resp))

	body, err := json.Marshal(resp)
	if err != nil {
		slog.Error(err.Error())
		resp = NewStatusInternalServerError[T](err.Error())
	}

	_, err = w.Write(body)
	if err != nil {
		slog.Error(err.Error())
		resp = NewStatusInternalServerError[T](err.Error())
	}
	// Last block
	w.WriteHeader(resp.StatusCode)
}
