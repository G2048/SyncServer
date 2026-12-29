package server

import (
	"log/slog"
	"net/http"
)

// For interception headers within middleware
// Read StatusCode from http handler
// Custom Headers for http middleware
type ResponseReaderWriter struct {
	http.ResponseWriter
	StatusCode int
	Headers    map[string]string
	body       []byte
}

// Singletone structure ResponseReaderWriter
//
// For once creating structure and intersepcion struction from another middleware
func WrapperResponseWriter(w http.ResponseWriter) *ResponseReaderWriter {
	if rw, ok := w.(*ResponseReaderWriter); ok {
		return rw
	}
	return NewResponseReaderWriter(w)
}

func NewResponseReaderWriter(w http.ResponseWriter) *ResponseReaderWriter {
	return &ResponseReaderWriter{
		w, http.StatusOK, make(map[string]string), nil,
	}
}

func (rw *ResponseReaderWriter) WriteHeader(statusCode int) {
	rw.StatusCode = statusCode
}
func (rw *ResponseReaderWriter) Write(body []byte) (int, error) {
	rw.body = append(rw.body, body...)
	return len(rw.body), nil
}
func (rw *ResponseReaderWriter) marshalError() []byte {
	var err error
	var body []byte = rw.body
	if rw.StatusCode >= http.StatusInternalServerError {
		httpErr := NewHttpError(rw.StatusCode, rw.body)
		body, err = httpErr.Marshal()
		if err != nil {
			slog.Warn(err.Error())
		}
	}
	return body
}

// Deferred call of a http.ResponseWriter.WriteHeader()
// with custom headers
func (rw *ResponseReaderWriter) Send() {
	for k, v := range rw.Headers {
		rw.Header().Set(k, v)
	}
	rw.ResponseWriter.WriteHeader(rw.StatusCode)
	if len(rw.body) > 0 {
		_, err := rw.ResponseWriter.Write(rw.marshalError())
		if err != nil {
			slog.Error(err.Error())
		}
	}
}
