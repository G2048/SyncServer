package client

import "net/http"

type ResponseReaderWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (rw *ResponseReaderWriter) WriteHeader(statusCode int) {
	rw.ResponseWriter.WriteHeader(statusCode)
	rw.StatusCode = statusCode
}

func NewResponseWriter() *ResponseReaderWriter {
	return &ResponseReaderWriter{}
}
func NewResponseWriter_() ResponseReaderWriter {
	return ResponseReaderWriter{}
}

func next(r http.ResponseWriter) {
	r.WriteHeader(211)
}
func test() {
	rw := NewResponseWriter()
	rw_ := NewResponseWriter_()
	next(rw)
	next(rw_)
}
