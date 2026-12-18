package pokemon

import "testing"

func TestMatchRouteFuzzy(t *testing.T) {
	index := RouteIndex{
		"viridian forest": {
			{Name: "Pikachu"},
		},
	}

	name, pokemons, found := MatchRoute(index, "Viridian Forst")

	if !found {
		t.Fatal("Expected fuzzy match")
	}

	if name != "viridian forest" {
		t.Fatalf("Expected Viridian Forest, got %s", name)
	}

	if len(pokemons) != 1 {
		t.Fatalf("Expected 1 Pokémon, got %d", len(pokemons))
	}
}
