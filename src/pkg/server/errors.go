package server

import (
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
	Received any `json:"received"`
	Expected any `json:"expected"`
}

func NewStatusUnprocessableEntity(err string, recived, expected any) *Response[UnprocessableEntityDetails] {
	return &Response[UnprocessableEntityDetails]{
		StatusCode: http.StatusUnprocessableEntity,
		ErrorMsg:   err,
		Details:    UnprocessableEntityDetails{recived, expected},
	}
}
