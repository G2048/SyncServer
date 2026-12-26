package server

import (
	"testing"
)

func TestServer(t *testing.T) {
	server := NewServer().
		AddEndpoint(Health())
	server.Run(nil)
}
