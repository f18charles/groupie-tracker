package models

import (
	"encoding/json"
	"testing"
)

func TestDateParsesFromJSON(t *testing.T) {
	raw := `{
        "id": 1,
        "dates": ["12-06-2019", "13-06-2019", "15-07-2019"]
    }`

	var date Date
	err := json.Unmarshal([]byte(raw), &date)
	if err != nil {
		t.Fatalf("failed to parse date: %v", err)
	}

	if date.ID != 1 {
		t.Errorf("got ID %d, want 1", date.ID)
	}
	if len(date.Dates) != 3 {
		t.Errorf("got %d dates, want 3", len(date.Dates))
	}
	if date.Dates[0] != "12-06-2019" {
		t.Errorf("got %q, want %q", date.Dates[0], "12-06-2019")
	}
}

func TestDateEmptyDates(t *testing.T) {
	raw := `{"id": 1, "dates": []}`

	var date Date
	err := json.Unmarshal([]byte(raw), &date)
	if err != nil {
		t.Fatalf("failed to parse date: %v", err)
	}
	if len(date.Dates) != 0 {
		t.Errorf("got %d dates, want 0", len(date.Dates))
	}
}

func TestDateMalformedJSON(t *testing.T) {
	raw := `{"id": "not-a-number"}`

	var date Date
	err := json.Unmarshal([]byte(raw), &date)
	if err == nil {
		t.Error("expected error for malformed JSON, got nil")
	}
}

func TestDatesWrapperParses(t *testing.T) {
	raw := `{
        "index": [
            {"id": 1, "dates": ["12-06-2019"]},
            {"id": 2, "dates": ["01-01-2020", "02-01-2020"]}
        ]
    }`

	var wrapper Dates
	err := json.Unmarshal([]byte(raw), &wrapper)
	if err != nil {
		t.Fatalf("failed to parse dates wrapper: %v", err)
	}
	if len(wrapper.Index) != 2 {
		t.Errorf("got %d entries, want 2", len(wrapper.Index))
	}
	if len(wrapper.Index[1].Dates) != 2 {
		t.Errorf("got %d dates for entry 2, want 2", len(wrapper.Index[1].Dates))
	}
}
