package pokemon

import "testing"

func TestLoadFromFile(t *testing.T) {
	pokemons, err := LoadFromFile("../../data/monsters.json")

	if err != nil {
		t.Fatalf("Failed to load Pokémon: %v", err)
	}

	if len(pokemons) == 0 {
		t.Fatal("Expected Pokémon data, got 0 Pokémon")
	}

	t.Logf("Successfully loaded %d Pokémon", len(pokemons))
	t.Logf("First Pokémon: %s", pokemons[0].Name)
}
