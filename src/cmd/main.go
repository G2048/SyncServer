package main

import (
	"log/slog"

	"github.com/G2048/SyncServer/src/config"
	"github.com/G2048/SyncServer/src/pkg/server"
)

func main() {
	config.Logger(slog.LevelDebug)
	server := server.NewServer().
		SetMiddleware(server.LoggerMiddleware).
		SetMiddleware(server.HeaderMiddleware).
		AddEndpoint(server.VersionInfo()).
		AddEndpoint(server.Health()).
		AddEndpoint(server.Test500()).
		AddEndpoint(server.TestPut())
		// AddEndpoint(routers_v1.SaveFileEndpoint())
	server.Run(nil)
}
