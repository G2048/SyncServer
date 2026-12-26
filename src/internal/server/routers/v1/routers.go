package v1

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/G2048/SyncServer/src/pkg/server"
)

const API = "/api/v1"

type SaveFileRequest struct {
	Name    string `json:"name"`
	Payload []byte `json:"payload"`
}

func (r SaveFileRequest) String() json.RawMessage {
	return json.RawMessage(`{"name": "string", "payload": "[]byte"}`)
}

type HttpUnpocessableEntity struct {
	Error     string          `json:"error"`
	Reciving  string          `json:"reciving"`
	Expecting json.RawMessage `json:"expecting"`
}

// func HttpError(reciving []byte, expecting fmt.Stringer) string {
// 	return fmt.Sprintf(`Cannot Unmarhsal payload. Reciving: "%s" Expected: %s`, string(reciving), expecting.String())
// }

type SaveFileResponse struct {
	Detail json.RawMessage `json:"detail"`
}

func SaveFileEndpoint() server.Endpoint {
	return server.Endpoint{
		Path:    API + "/file",
		Handler: saveFile,
		Method:  http.MethodPut,
	}
}
func saveFile(w http.ResponseWriter, r *http.Request) {
	var err error
	statusCode := 200
	resp := SaveFileResponse{Detail: json.RawMessage("success")}
	req := SaveFileRequest{}

	payload, err := io.ReadAll(r.Body)
	if err != nil {
		statusCode = 500
		slog.Error(err.Error())
	}

	err = json.Unmarshal(payload, req)
	if err != nil {
		slog.Error(err.Error())
		statusCode = 422
		// resp.Detail = HttpError(payload, req)
		http422 := HttpUnpocessableEntity{"Cannot Unmarhsal payload", string(payload), req.String()}
		resp.Detail = server.Marshall(http422)
	} else {
		resp.Detail = json.RawMessage(payload)
	}

	// resp.Detail = string(server.Marshall(payload))

	// Save file
	// size, err := core.SaveFile(core.File{Name: pay})
	// if err != nil {
	// 	statusCode = 500
	// 	slog.Error(err.Error())
	// }

	w.WriteHeader(statusCode)
	_, err = w.Write(server.Marshall(resp))
	if err != nil {
		statusCode = 500
		slog.Error(err.Error())
	}
}
