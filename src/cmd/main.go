package main

import (
	"log/slog"

	"github.com/G2048/SyncServer/src/config"
)

func main() {
	config.Logger(slog.LevelDebug)
}
