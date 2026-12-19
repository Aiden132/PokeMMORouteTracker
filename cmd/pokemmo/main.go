package main

import (
	"os"

	"github.com/Aiden132/PokeMMORouteTracker/internal/app"
	"github.com/Aiden132/PokeMMORouteTracker/internal/config"
)

func main() {
    cfg := config.Load()
    logger := app.NewLogger(cfg.LogLevel)

    application := app.New(cfg, logger)

    if err := application.Run(); err != nil {
        logger.Error("Application failed to start", "error", err)
        os.Exit(1)
    }
}
