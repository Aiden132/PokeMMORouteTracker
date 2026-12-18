package pokemon

import (
	"strings"
)

type RouteIndex map[string][]Pokemon

func BuildRouteIndex(pokemons []Pokemon) RouteIndex {
	index := make(RouteIndex)

	for _, p := range pokemons {
		for _, location := range p.Locations {
			name := strings.TrimSpace(location.LocationNameFull)

			if name == "" {
				name = strings.TrimSpace(location.LocationName)
			}

			if name == "" {
				continue
			}

			key := strings.ToLower(name)

			index[key] = append(index[key], p)
		}
	}

	return index
}
