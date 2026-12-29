package v1

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/G2048/SyncServer/src/internal/core"
	"github.com/G2048/SyncServer/src/pkg/server"
)

const API = "/api/v1"

func SaveFileEndpoint() server.Endpoint {
	return server.Endpoint{
		Path:    API + "/file",
		Handler: saveFile(),
		Method:  http.MethodPut,
	}
}

type SaveFileRequest struct {
	Name string `json:"name"`
}

func NewSaveFileRequest(name string) *Request[SaveFileRequest] {
	return &Request[SaveFileRequest]{Details: SaveFileRequest{Name: name}}
}

type SaveFileResponse struct {
	Status string `json:"status"`
}

// func NewSaveFileResponse() *Response[SaveFileResponse] {
// 	return &Response[SaveFileResponse]{
// 		SubResponse: SaveFileResponse{"success"},
// 	}
// }

func saveFile() server.HttpHandler {
	bf := func(payload *Request[SaveFileRequest]) (int, error) {
		return core.SaveFile(core.File{
			Name:    payload.Details.Name,
			Payload: payload.Payload,
		})
	}

	req := NewSaveFileRequest("")
	sfResp := SaveFileResponse{"success"}
	return ResponseWrapper(bf, req, sfResp)

	w, statusCode, r, err := ResponseWrapper()
	if err != nil {
		sfResp.Status = "fail"
	}
	r.SubResponse = sfResp
	// HINT: а что, если ResponseWrapper -> func(w http.ResponseWriter, statusCode int, resp Response[T])
	// f, err := ResponseWrapper()
	// if err != nil {
	// sfResp.Status = "fail"
	// }
	// f()

	DryResponse(w, statusCode, r)
	return w, r
}
func DryResponse[T any](w http.ResponseWriter, statusCode int, resp Response[T]) {
	_, err := w.Write(server.Marshall(resp))
	if err != nil {
		httpStatus := server.NewStatusInternalServerError(err.Error())
		statusCode = httpStatus.StatusCode
		slog.Error(err.Error())
	}
	// Last block
	w.WriteHeader(statusCode)
}

type BuisnessFunc[T, R any] func(*Request[T]) (R, error)

// Client Request
// | ->
// Read payload
// | ->
// Serialize payload to Expecting structure
// | ->
// Validation payload
// | ->
// Return 422 Error
// OR
// | ->
// Return Serialized fields
// | ->
// To pass a serialized fields to buisness function
// | ->
// Check error - if error - return 5хх
// OR
// | ->
// Serialized result of buisness function to response structure
// | ->
// Response to http client
func ResponseWrapper[T, R, V any](f BuisnessFunc[T, R], req *Request[T], subResp V) server.HttpHandler {
	var statusCode int = 200
	var resp = NewResponse(subResp)

	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		var httpStatus *server.StatusHttpError

		payload, httpErr := readPayload(w, r)
		SendStatusCode(w, httpErr)
		if httpErr != nil {
			// TODO: WRITE BEFORE RETURN!
			return
		}

		// Check 4xx - errors
		err = json.Unmarshal(payload, req)
		// slog.Info(fmt.Sprintf("Err=%s, req=%#+v", err.Error(), req))
		if err != nil {
			// resp.Detail = HttpError(payload, req)
			httpStatus = server.NewStatusUnprocessableEntity("Cannot Unmarhsal payload", string(payload), req.String())
			resp.Details, err = httpStatus.Marshal()
			slog.Info(fmt.Sprintf("resp=%#v,", resp))
			if err != nil {
				httpStatus = server.NewStatusInternalServerError("Cannot Unmarhsal 422")
				resp.Details, err = httpStatus.Marshal()
				if err != nil {
					panic(err)
				}
			}
			statusCode = httpStatus.StatusCode
		} else {
			resp.Details = json.RawMessage(payload)
			// Call of a buisness function
			// 5xx - errors
			_, err = f(req) // TODO:  ?????
			if err != nil {
				httpStatus = server.NewStatusInternalServerError(err.Error())
				statusCode = httpStatus.StatusCode
				slog.Error(err.Error())
				resp.Details = json.RawMessage(err.Error())
			}
		}

		// Serialize Response
		slog.Info(fmt.Sprintf("%#+v", resp))
		_, err = w.Write(server.Marshall(resp))
		if err != nil {
			httpStatus = server.NewStatusInternalServerError(err.Error())
			statusCode = httpStatus.StatusCode
			slog.Error(err.Error())
		}
		// Last block
		w.WriteHeader(statusCode)
	}
}
