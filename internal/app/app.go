package app

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/Aiden132/PokeMMORouteTracker/internal/config"
	"github.com/Aiden132/PokeMMORouteTracker/internal/ocr"
	"github.com/Aiden132/PokeMMORouteTracker/internal/pokemon"
	"github.com/Aiden132/PokeMMORouteTracker/internal/server"
	"github.com/Aiden132/PokeMMORouteTracker/internal/storage"
)

const requiredRouteConfirmations = 3

type App struct {
	Config         config.Config
	Logger         *slog.Logger
	Pokemons       []pokemon.Pokemon
	RouteIndex     pokemon.RouteIndex
	CurrentRoute   string
	CurrentPokemon []pokemon.PokemonEncounters
	Server         *server.Server
	CaughtStore    *storage.CaughtStore

	CandidateRoute string
	CandidateCount int
}

func New(cfg config.Config, logger *slog.Logger) *App {
    a := &App{
        Config: cfg,
        Logger: logger,
        Server: server.New(cfg.Port, logger),
    }

    a.Server.GetCurrentRoute = func() (string, []pokemon.PokemonEncounters) {
        return a.CurrentRoute, a.CurrentPokemon
    }

    a.Server.GetAllPokemon = func() []pokemon.Pokemon {
        return a.Pokemons
    }

    return a
}

func (a *App) DetectRoute() error {
	routeName, err := ocr.ReadCurrentRoute()
	if err != nil {
		a.ConfirmRoute("")
		return fmt.Errorf("read current route: %w", err)
	}

	matchedRoute, _, found := pokemon.MatchRoute(a.RouteIndex, routeName)
	if !found {
		a.ConfirmRoute("")
		return fmt.Errorf("route not found: %s", routeName)
	}

	a.ConfirmRoute(matchedRoute)

	return nil
}

func (a *App) ConfirmRoute(matchedRoute string) bool {
	if matchedRoute == "" {
		a.CandidateRoute = ""
		a.CandidateCount = 0
		return false
	}

	if matchedRoute == a.CurrentRoute {
		a.CandidateRoute = ""
		a.CandidateCount = 0
		return false
	}

	if matchedRoute != a.CandidateRoute {
		a.CandidateRoute = matchedRoute
		a.CandidateCount = 1
	} else {
		a.CandidateCount++
	}

	a.Logger.Info("Checking route detection",
		"candidate", a.CandidateRoute,
		"confirmations", a.CandidateCount,
		"required", requiredRouteConfirmations,
	)

	if a.CandidateCount < requiredRouteConfirmations {
		return false
	}

	a.CurrentRoute = matchedRoute
	a.CurrentPokemon = pokemon.GetRoutePokemon(a.RouteIndex, matchedRoute)

	a.Logger.Info("Route changed",
		"route", a.CurrentRoute,
		"pokemon_count", len(a.CurrentPokemon),
	)

	a.CandidateRoute = ""
	a.CandidateCount = 0

	return true
}

func (a *App) StartRouteDetection() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	a.Logger.Info("Automatic route detection started")

	for range ticker.C {
		if err := a.DetectRoute(); err != nil {
			a.Logger.Error("Route detection failed", "error", err)
		}
	}
}

func (a *App) Run() error {
	if err := os.MkdirAll(a.Config.DataDir, 0755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	a.Logger.Info("PokéMMO Companion starting")

	a.Logger.Info("Configuration loaded",
		"port", a.Config.Port,
		"data_dir", a.Config.DataDir,
		"log_level", a.Config.LogLevel,
	)

	// Load Pokemon database.
	pokemonPath := filepath.Join(a.Config.DataDir, "monsters.json")

	pokemons, err := pokemon.LoadFromFile(pokemonPath)
	if err != nil {
		return fmt.Errorf("load Pokemon data: %w", err)
	}

	a.Pokemons = pokemons
	a.RouteIndex = pokemon.BuildRouteIndex(pokemons)

	a.Logger.Info("Pokemon data loaded",
		"pokemon_count", len(a.Pokemons),
		"route_count", len(a.RouteIndex),
	)

	// Initialize caught Pokemon storage.
	caughtStore, err := storage.NewCaughtStore(a.Config.DataDir)
	if err != nil {
		return fmt.Errorf("initialize caught Pokemon storage: %w", err)
	}

	a.CaughtStore = caughtStore
	a.Server.CaughtStore = a.CaughtStore

	a.Logger.Info("Caught Pokemon storage initialized",
		"caught_count", len(a.CaughtStore.GetAll()),
	)

	// Start automatic route detection.
	go a.StartRouteDetection()

	// Start HTTP server.
	if err := a.Server.Start(); err != nil {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
