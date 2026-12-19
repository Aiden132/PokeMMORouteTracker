package pokemon

import "testing"

func TestMatchRouteFuzzy(t *testing.T) {
	index := RouteIndex{
		"viridian forest": {
			{
				Pokemon: Pokemon{
					ID:   25,
					Name: "Pikachu",
				},
				Location: Location{
					LocationName:     "Viridian Forest",
					LocationNameFull: "Viridian Forest",
					RarityDay:        "20%",
				},
			},
		},
	}

	name, encounters, found := MatchRoute(index, "Viridian Forst")

	if !found {
		t.Fatal("Expected fuzzy match")
	}

	if name != "viridian forest" {
		t.Fatalf("Expected Viridian Forest, got %s", name)
	}

	if len(encounters) != 1 {
		t.Fatalf("Expected 1 encounter, got %d", len(encounters))
	}

	if encounters[0].Pokemon.Name != "Pikachu" {
		t.Fatalf("Expected Pikachu, got %s", encounters[0].Pokemon.Name)
	}

	if encounters[0].Location.RarityDay != "20%" {
		t.Fatalf("Expected 20%% encounter rate, got %s", encounters[0].Location.RarityDay)
	}
}
