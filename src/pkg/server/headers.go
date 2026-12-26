package server

import "net/http"

// For read StatusCode from http handler
type ResponseReaderWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (rw *ResponseReaderWriter) WriteHeader(statusCode int) {
	rw.ResponseWriter.WriteHeader(statusCode)
	rw.StatusCode = statusCode
}
func NewResponseReaderWriter(w http.ResponseWriter) *ResponseReaderWriter {
	return &ResponseReaderWriter{w, http.StatusOK}
}
