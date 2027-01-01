package server

import (
	"net/http"
)

type ErrorResponser interface {
	Responser
	error
}
type HttpError[T any] struct {
	Response[T]
}

func NewHttpError[T any](error) *HttpError[T] {
	return &HttpError[T]{}
}
func (e *HttpError[T]) Error() string {
	return e.String()
}

func NewStatusInternalServerError[T any](err string, expReq T) *HttpError[T] {
	return &HttpError[T]{
		StatusCode: http.StatusInternalServerError,
		ErrorMsg:   err,
	}
}

func NewStatusBadRequest[T any](err string) *HttpError[T] {
	return &HttpError[T]{
		StatusCode: http.StatusBadRequest,
		ErrorMsg:   err,
	}
}

type UnprocessableEntityDetails struct {
	Received any `json:"received"`
	Expected any `json:"expected"`
}

func NewStatusUnprocessableEntity(err string, recived, expected any) *HttpError[UnprocessableEntityDetails] {
	return &HttpError[UnprocessableEntityDetails]{
		StatusCode: http.StatusUnprocessableEntity,
		ErrorMsg:   err,
		Details:    UnprocessableEntityDetails{recived, expected},
	}
}
