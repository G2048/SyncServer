package server

import (
	"testing"
)

func TestServer(t *testing.T) {
	server := NewServer().
		SetMiddleware(LoggerMiddleware).
		// SetMiddleware(HeaderMiddleware).
		AddEndpoint(Health())
	server.Run(nil)
}
