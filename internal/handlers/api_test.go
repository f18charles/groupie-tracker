package models

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// --- SECTION 1: Model Validation Tests ---
// These ensure your structs match the JSON format

func TestArtistParsesFromJSON(t *testing.T) {
	raw := `{"id": 1, "name": "Queen", "members": ["Freddie Mercury"], "creationDate": 1970}`
	var artist Artist
	if err := json.Unmarshal([]byte(raw), &artist); err != nil {
		t.Fatalf("failed to parse artist: %v", err)
	}
	if artist.Name != "Queen" {
		t.Errorf("got %s, want Queen", artist.Name)
	}
}

func TestRelationParsesFromJSON(t *testing.T) {
	raw := `{"id": 1, "datesLocations": {"london-uk": ["12-06-2019"]}}`
	var relation Relation
	if err := json.Unmarshal([]byte(raw), &relation); err != nil {
		t.Fatalf("failed to parse relation: %v", err)
	}
	if _, ok := relation.DatesLocations["london-uk"]; !ok {
		t.Error("expected location london-uk not found")
	}
}

// --- SECTION 2: API & Network Tests ---
// These ensure your Fetcher handles server communication correctly

func TestFetchData_Success(t *testing.T) {
	// Create a mock server to simulate the Groupie Trackers API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": 1, "name": "Queen"}`))
	}))
	defer server.Close()

	var artist Artist
	// Using the FetchData function we'll define in our logic
	err := FetchData(server.URL, &artist)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if artist.Name != "Queen" {
		t.Errorf("expected Queen, got %s", artist.Name)
	}
}

func TestFetchData_StatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	var artist Artist
	err := FetchData(server.URL, &artist)

	if err == nil {
		t.Error("expected an error for 404 status, got nil")
	}
}
