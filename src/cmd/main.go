package main

import (
	"log/slog"

	"github.com/G2048/SyncServer/config"
)

func main() {
	config.NewLogger(slog.LevelDebug)
}
