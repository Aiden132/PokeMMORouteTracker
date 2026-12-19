package pokemon

func GetRouteEncounters(index RouteIndex, routeName string) []Encounter {
	key := normalizeLocation(routeName)

	encounters, exists := index[key]
	if !exists {
		return nil
	}

	return encounters
}

func GroupEncountersByPokemon(encounters []Encounter) []PokemonEncounters {
	var routeEncounters []PokemonEncounters

	positions := make(map[int]int)

	for _, e := range encounters {
		position, exists := positions[e.Pokemon.ID]
		if exists {
			routeEncounters[position].Encounters = append(routeEncounters[position].Encounters, e.Location)
		} else {
			positions[e.Pokemon.ID] = len(routeEncounters)

			routeEncounters = append(routeEncounters, PokemonEncounters{
				Pokemon:    e.Pokemon,
				Encounters: []Location{e.Location},
			})
		}
	}
	return routeEncounters
}

func GetRoutePokemon(index RouteIndex, routeName string) []PokemonEncounters {
	encounters := GetRouteEncounters(index, routeName)

	if len(encounters) == 0 {
		return nil
	}

	return GroupEncountersByPokemon(encounters)
}

func FilterSeason(pokemon []PokemonEncounters, season string) []PokemonEncounters{
	var filtered []PokemonEncounters

	for _, p := range pokemon {
		var matchingEncounters []Location
		for _, e := range p.Encounters{
			if e.Season == season {
				matchingEncounters = append(matchingEncounters, e)
			}
		}
		if len(matchingEncounters) > 0 {
			filtered = append(filtered, PokemonEncounters{
				Pokemon: p.Pokemon,
				Encounters: matchingEncounters,
			})
		}
	}

	return filtered
}
