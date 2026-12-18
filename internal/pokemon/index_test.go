package pokemon

import (
	"strings"
	"testing"
)

func TestBuildRouteIndex(t *testing.T) {
	pokemons, err := LoadFromFile("../../data/monsters.json")
	if err != nil {
		t.Fatalf("Failed to load Pokémon: %v", err)
	}

	index := BuildRouteIndex(pokemons)

	if len(index) == 0 {
		t.Fatal("Expected route index to contain locations")
	}

	// Get the first Pokémon's first location.
	firstPokemon := pokemons[0]

	if len(firstPokemon.Locations) == 0 {
		t.Fatal("First Pokémon has no locations to test")
	}

	location := firstPokemon.Locations[0]
	name := strings.TrimSpace(location.LocationNameFull)

	if name == "" {
		name = strings.TrimSpace(location.LocationName)
	}

	key := strings.ToLower(name)

	foundPokemon := index[key]

	if len(foundPokemon) == 0 {
		t.Fatalf("Expected Pokémon at location %q", name)
	}

	t.Logf("Successfully indexed %d locations", len(index))
	t.Logf("Test location: %s", name)
	t.Logf("Pokémon found at location: %d", len(foundPokemon))
}
