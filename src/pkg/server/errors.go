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

func NewStatusBadRequest(err string) *Response[any] {
	return &Response[any]{
		StatusCode: http.StatusBadRequest,
		ErrorMsg:   err,
	}
}
