package server

import (
	"encoding/json"
	"net/http"
)

func NewStatusInternalServerError[T any](err string) *Response[T] {
	return &Response[T]{
		StatusCode: http.StatusInternalServerError,
		ErrorMsg:   err,
	}
}

func NewStatusBadRequest[T any](err string) *Response[T] {
	return &Response[T]{
		StatusCode: http.StatusBadRequest,
		ErrorMsg:   err,
	}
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
