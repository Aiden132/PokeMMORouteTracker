package app

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/Aiden132/PokeMMORouteTracker/internal/config"
	"github.com/Aiden132/PokeMMORouteTracker/internal/pokemon"
	"github.com/Aiden132/PokeMMORouteTracker/internal/server"
)

type App struct {
	Config     config.Config
	Logger     *slog.Logger
	Pokemons   []pokemon.Pokemon
	RouteIndex pokemon.RouteIndex
	Server     *server.Server
}

func New(cfg config.Config, logger *slog.Logger) *App {
	return &App{
		Config: cfg,
		Logger: logger,
		Server: server.New(cfg.Port, logger),
	}
}

func (a *App) Run() error {
	if err := os.MkdirAll(a.Config.DataDir, 0755); err != nil {
		a.Logger.Error("Failed to create data directory", "error", err)
		return fmt.Errorf("create data directory: %w", err)
	}

	a.Logger.Info("PokéMMO Companion starting")
	a.Logger.Info("Configuration loaded",
		"port", a.Config.Port,
		"data_dir", a.Config.DataDir,
		"log_level", a.Config.LogLevel,
	)

	pokemonPath := filepath.Join(a.Config.DataDir, "monsters.json")
	pokemons, err := pokemon.LoadFromFile(pokemonPath)

	if err != nil {
		a.Logger.Error("Failed to load Pokemon data", "error", err)
		return fmt.Errorf("load Pokemon data: %w", err)
	}

	a.Pokemons = pokemons
	a.RouteIndex = pokemon.BuildRouteIndex(pokemons)

	a.Logger.Info("Pokemon data loaded", "pokemon_count", len(a.Pokemons), "rout_count", len(a.RouteIndex))

	if err := a.Server.Start(); err != nil {
		a.Logger.Error("HTTP server failed", "error", err)
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
