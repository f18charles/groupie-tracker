// models/location_test.go
package models

import (
	"encoding/json"
	"testing"
)

func TestLocationParsesFromJSON(t *testing.T) {
	raw := `{
        "id": 1,
        "locations": ["london-uk", "paris-france", "new_york-usa"]
    }`

	var location Location
	err := json.Unmarshal([]byte(raw), &location)
	if err != nil {
		t.Fatalf("failed to parse location: %v", err)
	}

	if location.ID != 1 {
		t.Errorf("got ID %d, want 1", location.ID)
	}
	if len(location.Locations) != 3 {
		t.Errorf("got %d locations, want 3", len(location.Locations))
	}
	if location.Locations[0] != "london-uk" {
		t.Errorf("got %q, want %q", location.Locations[0], "london-uk")
	}
}

func TestLocationEmptyLocations(t *testing.T) {
	raw := `{"id": 1, "locations": []}`

	var location Location
	err := json.Unmarshal([]byte(raw), &location)
	if err != nil {
		t.Fatalf("failed to parse location: %v", err)
	}
	if len(location.Locations) != 0 {
		t.Errorf("got %d locations, want 0", len(location.Locations))
	}
}

func TestLocationMalformedJSON(t *testing.T) {
	raw := `{"id": "not-a-number"}`

	var location Location
	err := json.Unmarshal([]byte(raw), &location)
	if err == nil {
		t.Error("expected error for malformed JSON, got nil")
	}
}

func TestLocationsWrapperParses(t *testing.T) {
	raw := `{
        "index": [
            {"id": 1, "locations": ["london-uk"]},
            {"id": 2, "locations": ["paris-france", "berlin-germany"]}
        ]
    }`

	var wrapper Locations
	err := json.Unmarshal([]byte(raw), &wrapper)
	if err != nil {
		t.Fatalf("failed to parse locations wrapper: %v", err)
	}
	if len(wrapper.Index) != 2 {
		t.Errorf("got %d entries, want 2", len(wrapper.Index))
	}
	if len(wrapper.Index[1].Locations) != 2 {
		t.Errorf("got %d locations for entry 2, want 2", len(wrapper.Index[1].Locations))
	}
}
