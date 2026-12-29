package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

// Expecting statusCode
//
// Serializing a expeting struct{} Response
func WriteResponse[Resp any](w http.ResponseWriter, statusCode int, resp Resp) {
	var httpErr *Response[Resp]
	var err error

	// Serialize Response
	slog.Debug(fmt.Sprintf("%#+v", resp))

	body, err := json.Marshal(resp)
	if err != nil {
		slog.Error(err.Error())
		httpErr = NewStatusInternalServerError[Resp](err.Error())
	}

	_, err = w.Write(body)
	if err != nil {
		slog.Error(err.Error())
		httpErr = NewStatusInternalServerError[Resp](err.Error())
		statusCode = httpErr.StatusCode
	}
	// Last block
	w.WriteHeader(statusCode)
}
