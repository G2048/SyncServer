package server

import (
	"encoding/json"
	"fmt"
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

func NewStatusInternalServerError[T any](err string) *Response[T] {
	return &Response[T]{
		StatusCode: http.StatusInternalServerError,
		ErrorMsg:   err,
	}
}

func NewStatusBadRequest(err string) *Response[any] {
	return &Response[any]{
		StatusCode: http.StatusBadRequest,
		ErrorMsg:   err,
	}
}
