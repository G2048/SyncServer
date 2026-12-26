package main

import (
	"log/slog"

	"github.com/G2048/SyncServer/src/config"
	"github.com/G2048/SyncServer/src/pkg/server"
)

func main() {
	config.Logger(slog.LevelInfo)
	server := server.NewServer().
		SetMiddleware(server.LoggerMiddleware).
		SetMiddleware(server.HeaderMiddleware).
		AddEndpoint(server.VersionInfo()).
		AddEndpoint(server.Health())
	server.Run(nil)
}
