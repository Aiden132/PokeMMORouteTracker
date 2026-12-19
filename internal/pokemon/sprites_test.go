package pokemon

import (
	"path/filepath"
	"testing"
)

func TestGetSprite(t *testing.T) {
	tests := []struct {
		name     string
		id       int
		gender   string
		shiny    bool
		expected string
	}{
		{"Male", 1, "male", false, "1-0.png"},
		{"Shiny Male", 1, "male", true, "1-0-s.png"},
		{"Female", 1, "female", false, "1-1.png"},
		{"Shiny Female", 1, "female", true, "1-1-s.png"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := GetSprite(test.id, test.gender, test.shiny)

			if result != test.expected {
				t.Errorf("Expected %s, got %s", test.expected, result)
			}
		})
	}
}

func TestGetPokemonSprite(t *testing.T) {
	pikachu := Pokemon{
		ID:   25,
		Name: "Pikachu",
	}

	result := GetPokemonSprite(pikachu, "male", false)

	expected := "25-0.png"

	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
func TestGetPokemonSpritePath(t *testing.T) {
	pikachu := Pokemon{
		ID:   25,
		Name: "Pikachu",
	}

	result := GetPokemonSpritePath("data/monstericons", pikachu, "male", false)

	expected := filepath.Join("data/monstericons", "25-0.png")

	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
func TestSpriteExists(t *testing.T) {
	path := "../../data/monstericons/1-0.png"

	if !SpriteExists(path) {
		t.Fatalf("Expected sprite to exist at %s", path)
	}

	t.Logf("Successfully found sprite: %s", path)
}
