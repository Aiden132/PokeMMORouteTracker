package app

import (
	"log/slog"
	"os"

	"github.com/Aiden132/PokeMMORouteTracker/internal/config"
)

type App struct {
	Config config.Config
	Logger *slog.Logger
}

func New(cfg config.Config, logger *slog.Logger) *App {
    return &App{
   		Config: cfg,
		Logger: logger,
    }
}

func (a *App) Run() error {
	if err := os.MkdirAll(a.Config.DataDir, 0755); err != nil {
		return err
	}

	a.Logger.Info("PokéMMO Companion starting")
	a.Logger.Info("Configuration loaded",
		"port", a.Config.Port,
		"data_dir", a.Config.DataDir,
		"log_level", a.Config.LogLevel,
	)

    return nil
}
