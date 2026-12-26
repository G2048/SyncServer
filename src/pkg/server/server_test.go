package server

import (
	"testing"
)

func TestServer(t *testing.T) {
	server := NewServer().
		SetMiddleware(LoggerMiddleware).
		AddEndpoint(Health())
	server.Run(nil)
}
