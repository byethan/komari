package main

import (
	"log/slog"

	"github.com/byethan/komari/cmd"
	"github.com/byethan/komari/utils"
	logger "github.com/byethan/komari/utils/log"
)

func main() {
	if utils.VersionHash == "unknown" {
		logger.Setup(slog.LevelDebug)
	} else {
		logger.Setup(slog.LevelInfo)
	}

	logger.Infof("server", "Komari Monitor %s (hash: %s)", utils.CurrentVersion, utils.VersionHash)

	cmd.Execute()
}
