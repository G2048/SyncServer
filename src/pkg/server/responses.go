package server

import (
	"encoding/json"
	jsonV2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

type Responser interface {
	WriteResponse(http.ResponseWriter)
}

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

// Serializing a expeting Response for any T struct{}
func (resp *Response[T]) WriteResponse(w http.ResponseWriter) {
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

func (resp *Response[T]) ValidationRequest(rc io.ReadCloser, expReq RequestValidator) error {
	dec := json.NewDecoder(rc)
	// dec.DisallowUnknownFields()
	err := dec.Decode(expReq)
	if err != nil {
		slog.Error(err.Error())
		// 400
		if errors.Is(err, io.EOF) {
			resp.StatusCode = 400
			resp.ErrorMsg = "Body Must not be empty"
			expReq.Change(true)
			return errors.New(resp.ErrorMsg)
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			resp.StatusCode = 400
			resp.ErrorMsg = "Not a valid json"
			expReq.Change(true)
			return errors.New(resp.ErrorMsg)
		}
		//422 unknow field
		if _, ok := errors.AsType[*jsonV2.SemanticError](err); ok {
			resp.StatusCode = 422
			resp.ErrorMsg = "unknow field"
			expReq.Change(true)
			return errors.New(resp.ErrorMsg)
		}
	}
	// 400
	if dec.More() {
		resp.StatusCode = 400
		resp.ErrorMsg = "Must be only one json"
		expReq.Change(true)
		return errors.New(resp.ErrorMsg)
	}
	slog.Warn(fmt.Sprintf("%#v", expReq))
	return nil
}
