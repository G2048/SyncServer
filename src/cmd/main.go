package main

import (
	"log/slog"

	"github.com/G2048/SyncServer/src/config"
	v1 "github.com/G2048/SyncServer/src/internal/server/routers/v1"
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
		AddEndpoint(server.TestPut()).
		AddEndpoint(v1.SaveFileEndpoint())
	server.Run(nil)
}
