package pokemon

import (
	"encoding/json"
	"fmt"
	"os"
)

func LoadFromFile(path string) ([]Pokemon, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read Pokémon data: %w", err)
	}

	var pokemons []Pokemon

	if err := json.Unmarshal(data, &pokemons); err != nil {
		return nil, fmt.Errorf("decode Pokémon data: %w", err)
	}

	return pokemons, nil
}
