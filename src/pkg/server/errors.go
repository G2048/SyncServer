package server

import (
	"encoding/json"
	"fmt"
)

// TODO: добавить HttpError -> Error() -> json
type HttpError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"error"`
}

func (e HttpError) Marshal() ([]byte, error) {
	return json.Marshal(e)
}
func (e HttpError) String() string {
	return fmt.Sprintf(`{"status_code": "%d","error": "%s"}`, e.StatusCode, e.Message)
}
func (e HttpError) Error() string {
	return e.String()
}

func NewHttpError(statusCode int, message []byte) *HttpError {
	return &HttpError{statusCode, string(message)}
}
