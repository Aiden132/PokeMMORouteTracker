package app

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/Aiden132/PokeMMORouteTracker/internal/config"
	"github.com/Aiden132/PokeMMORouteTracker/internal/pokemon"
)

func TestConfirmRoute(t *testing.T) {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	application := New(cfg, logger)

	// Load the Pokemon database.
	pokemonPath := filepath.Join("..", "..", "data", "monsters.json")

	pokemons, err := pokemon.LoadFromFile(pokemonPath)
	if err != nil {
		t.Fatalf("Failed to load Pokemon: %v", err)
	}

	application.Pokemons = pokemons
	application.RouteIndex = pokemon.BuildRouteIndex(pokemons)

	// First reading.
	if application.ConfirmRoute("route 110") {
		t.Fatal("Route confirmed after one reading")
	}

	// Second reading.
	if application.ConfirmRoute("route 110") {
		t.Fatal("Route confirmed after two readings")
	}

	// Third reading should confirm the route.
	if !application.ConfirmRoute("route 110") {
		t.Fatal("Route was not confirmed after three readings")
	}

	// Verify the confirmed route.
	if application.CurrentRoute != "route 110" {
		t.Fatalf("Expected route 110, got %s", application.CurrentRoute)
	}

	// Verify Pokemon encounters were loaded.
	if len(application.CurrentPokemon) == 0 {
		t.Fatal("Expected Pokemon encounters")
	}

	t.Logf("Confirmed route: %s", application.CurrentRoute)
	t.Logf("Pokemon found: %d", len(application.CurrentPokemon))
}
