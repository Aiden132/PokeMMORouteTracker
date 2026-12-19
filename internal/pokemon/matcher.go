package pokemon

import (
	"regexp"
	"strings"
)

var numberedRouteRegex = regexp.MustCompile(`^route\s+\d+$`)

func MatchRoute(index RouteIndex, ocrText string) (string, []Encounter, bool) {
	search := normalizeLocation(ocrText)

	if search == "" {
		return "", nil, false
	}

	// First, check for an exact match.
	if encounters, exists := index[search]; exists {
		return search, encounters, true
	}

	// Never fuzzy-match numbered routes.
	// For example, Route 10 must never become Route 110.
	if isNumberedRoute(search) {
		return "", nil, false
	}

	// Find the closest named location.
	bestMatch := ""
	bestDistance := 3
	ambiguous := false

	for location := range index {
		// Skip numbered routes during fuzzy matching.
		if isNumberedRoute(location) {
			continue
		}

		distance := levenshtein(search, location)

		if distance < bestDistance {
			bestDistance = distance
			bestMatch = location
			ambiguous = false
		} else if distance == bestDistance {
			ambiguous = true
		}
	}

	// Reject matches that are too distant or ambiguous.
	if bestMatch == "" || ambiguous {
		return "", nil, false
	}

	return bestMatch, index[bestMatch], true
}

func normalizeLocation(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func isNumberedRoute(name string) bool {
	return numberedRouteRegex.MatchString(name)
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
