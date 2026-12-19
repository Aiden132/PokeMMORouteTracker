package pokemon

import "strings"

func MatchRoute(index RouteIndex, ocrText string) (string, []Encounter, bool) {
	search := normalizeLocation(ocrText)

	if search == "" {
		return "", nil, false
	}

	//Match
	if encounters, exists := index[search]; exists {
		return search, encounters, true
	}

	//Fuzzy
	bestMatch := ""
	bestDistance := 3

	for location := range index {
		distance := levenshtein(search, location)

		if distance < bestDistance {
			bestDistance = distance
			bestMatch = location
		}
	}

	if bestMatch != "" {
		return bestMatch, index[bestMatch], true
	}

	return "", nil, false
}

func normalizeLocation(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func levenshtein(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}

	if len(b) == 0 {
		return len(a)
	}

	previous := make([]int, len(b)+1)

	for j := range previous {
		previous[j] = j
	}

	for i := 1; i <= len(a); i++ {
		current := make([]int, len(b)+1)
		current[0] = i

		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}

			deletion := previous[j] + 1
			insertion := current[j-1] + 1
			substitution := previous[j-1] + cost

			current[j] = min(deletion, insertion, substitution)
		}

		previous = current
	}

	return previous[len(b)]
}
