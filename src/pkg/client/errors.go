package client

import "fmt"

type HttpError struct {
	StatusCode int
	Body       []byte
}

func (e HttpError) Error() string {
	return fmt.Sprintf("StatusCode: %d, Body: %s", e.StatusCode, string(e.Body))
}

func NewHttpError(status int, body []byte) *HttpError {
	return &HttpError{status, body}
}
