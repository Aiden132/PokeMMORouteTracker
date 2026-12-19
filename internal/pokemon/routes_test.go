package pokemon

import "testing"

func loadTestRouteIndex(t *testing.T) RouteIndex {
	t.Helper()

	pokemons, err := LoadFromFile("../../data/monsters.json")
	if err != nil {
		t.Fatalf("Failed to load Pokémon: %v", err)
	}

	return BuildRouteIndex(pokemons)
}

func TestGetRouteEncounters(t *testing.T) {
	index := loadTestRouteIndex(t)

	encounters := GetRouteEncounters(index, "Viridian Forest")

	if len(encounters) == 0 {
		t.Fatal("Expected encounters, got none")
	}

	t.Logf("Found %d encounter entries", len(encounters))
}

func TestGroupEncountersByPokemon(t *testing.T) {
	index := loadTestRouteIndex(t)

	encounters := GetRouteEncounters(index, "Viridian Forest")
	grouped := GroupEncountersByPokemon(encounters)

	if len(grouped) != 12 {
		t.Fatalf("Expected 12 unique Pokémon, got %d", len(grouped))
	}

	total := 0

	for _, group := range grouped {
		total += len(group.Encounters)

		t.Logf("%s has %d encounter records",
			group.Pokemon.Name,
			len(group.Encounters),
		)
	}

	if total != len(encounters) {
		t.Fatalf("Expected %d encounters after grouping, got %d",
			len(encounters), total)
	}
}

func TestGetRoutePokemon(t *testing.T) {
	index := loadTestRouteIndex(t)

	routePokemon := GetRoutePokemon(index, "Viridian Forest")

	if len(routePokemon) != 12 {
		t.Fatalf("Expected 12 Pokémon, got %d", len(routePokemon))
	}

	missing := GetRoutePokemon(index, "Fake Route")

	if missing != nil {
		t.Fatal("Expected nil for unknown route")
	}
}

func TestFilterSeason(t *testing.T) {
	index := loadTestRouteIndex(t)

	// Get all Pokémon available in Viridian Forest.
	pokemon := GetRoutePokemon(index, "Viridian Forest")

	// Filter encounters to Summer.
	filtered := FilterSeason(pokemon, "Summer")

	if len(filtered) == 0 {
		t.Fatal("Expected Summer encounters, got none")
	}

	// Verify every returned encounter is from Summer.
	for _, p := range filtered {
		for _, encounter := range p.Encounters {
			if encounter.Season != "Summer" {
				t.Errorf(
					"Expected Summer encounter for %s, got %s",
					p.Pokemon.Name,
					encounter.Season,
				)
			}
		}

		t.Logf("%s has %d Summer encounters",
			p.Pokemon.Name,
			len(p.Encounters),
		)
	}
}
