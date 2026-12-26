package v1

import (
	"fmt"
	"testing"

	"github.com/G2048/SyncServer/src/pkg/server"
)

func TestMarshall(t *testing.T) {
	resp := SaveFileResponse{
		Detail: "success",
	}

	jsonResp := server.Marshall(resp)
	if string(jsonResp) == "null" {
		t.Fatal("Cannot be null!")
	}
	if jsonResp == nil {
		t.Fatal("Cannot be nil!")
	}

	if len(jsonResp) == 0 {
		t.Fatal("Cannot be zero!")
	}
	t.Log(fmt.Sprintf("%s", string(jsonResp)))
}
