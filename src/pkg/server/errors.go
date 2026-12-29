package server

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type StatusHttpError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"error"`
	Details    any    `json:"details,omitempty"`
}

func NewStatusError(statusCode int, error []byte) *StatusHttpError {
	return &StatusHttpError{statusCode, string(error), nil}
}
func (e StatusHttpError) String() string {
	return fmt.Sprintf(`{"status_code": "%d","error": "%s"}`, e.StatusCode, e.Message)
}
func (e StatusHttpError) Error() string {
	return e.String()
}
func (e StatusHttpError) Marshal() ([]byte, error) {
	return json.Marshal(e)
}
func NewStatusUnprocessableEntity(msg, recived, expected string) *StatusHttpError {
	return &StatusHttpError{
		StatusCode: http.StatusUnprocessableEntity,
		Message:    msg,
		Details: struct {
			Received string          `json:"received"`
			Expected json.RawMessage `json:"expected"`
		}{recived, json.RawMessage(expected)},
	}
}

func NewStatusInternalServerError(msg string) *StatusHttpError {
	return &StatusHttpError{
		StatusCode: http.StatusInternalServerError,
		Message:    msg,
	}
}

func NewStatusBadRequest(msg string) *StatusHttpError {
	return &StatusHttpError{
		StatusCode: http.StatusBadRequest,
		Message:    msg,
	}
}
