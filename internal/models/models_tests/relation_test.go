package models

import (
	"encoding/json"
	"testing"
)

func TestRelationParsesFromJSON(t *testing.T) {
	raw := `{
        "id": 1,
        "datesLocations": {
            "london-uk":    ["12-06-2019", "13-06-2019"],
            "paris-france": ["15-06-2019"]
        }
    }`

	var relation Relation
	err := json.Unmarshal([]byte(raw), &relation)
	if err != nil {
		t.Fatalf("failed to parse relation: %v", err)
	}

	if relation.ID != 1 {
		t.Errorf("got ID %d, want 1", relation.ID)
	}
	if len(relation.DatesLocations) != 2 {
		t.Errorf("got %d locations, want 2", len(relation.DatesLocations))
	}
}

func TestRelationLocationHasCorrectDates(t *testing.T) {
	raw := `{
        "id": 1,
        "datesLocations": {
            "london-uk":    ["12-06-2019", "13-06-2019"],
            "paris-france": ["15-06-2019"]
        }
    }`

	var relation Relation
	err := json.Unmarshal([]byte(raw), &relation)
	if err != nil {
		t.Fatalf("failed to parse relation: %v", err)
	}

	tests := []struct {
		location  string
		wantDates int
	}{
		{"london-uk", 2},
		{"paris-france", 1},
	}

	for _, tt := range tests {
		t.Run(tt.location, func(t *testing.T) {
			dates, ok := relation.DatesLocations[tt.location]
			if !ok {
				t.Fatalf("location %q not found in datesLocations", tt.location)
			}
			if len(dates) != tt.wantDates {
				t.Errorf("got %d dates, want %d", len(dates), tt.wantDates)
			}
		})
	}
}

func TestRelationMissingLocation(t *testing.T) {
	raw := `{"id": 1, "datesLocations": {}}`

	var relation Relation
	err := json.Unmarshal([]byte(raw), &relation)
	if err != nil {
		t.Fatalf("failed to parse relation: %v", err)
	}

	_, ok := relation.DatesLocations["london-uk"]
	if ok {
		t.Error("expected london-uk to be missing, but it was found")
	}
}

func TestRelationsWrapperParses(t *testing.T) {
	raw := `{
        "index": [
            {"id": 1, "datesLocations": {"london-uk": ["12-06-2019"]}},
            {"id": 2, "datesLocations": {"berlin-germany": ["01-01-2020"]}}
        ]
    }`

	var wrapper Relations
	err := json.Unmarshal([]byte(raw), &wrapper)
	if err != nil {
		t.Fatalf("failed to parse relations wrapper: %v", err)
	}
	if len(wrapper.Index) != 2 {
		t.Errorf("got %d entries, want 2", len(wrapper.Index))
	}
}
