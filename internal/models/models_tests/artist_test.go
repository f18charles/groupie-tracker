// models/artist_test.go
package models

import (
	"encoding/json"
	"testing"
)

func TestArtistParsesFromJSON(t *testing.T) {
	raw := `{
        "id": 1,
        "name": "Queen",
        "image": "https://example.com/queen.jpg",
        "members": ["Freddie Mercury", "Brian May"],
        "creationDate": 1970,
        "firstAlbum": "14-07-1973"
    }`

	var artist Artist
	err := json.Unmarshal([]byte(raw), &artist)
	if err != nil {
		t.Fatalf("failed to parse artist: %v", err)
	}

	tests := []struct {
		name string
		got  interface{}
		want interface{}
	}{
		{"ID", artist.ID, 1},
		{"Name", artist.Name, "Queen"},
		{"Image", artist.Image, "https://example.com/queen.jpg"},
		{"FirstAlbum", artist.FirstAlbum, "14-07-1973"},
		{"CreationDate", artist.CreationDate, 1970},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}

	if len(artist.Members) != 2 {
		t.Errorf("got %d members, want 2", len(artist.Members))
	}
	if artist.Members[0] != "Freddie Mercury" {
		t.Errorf("got %q, want %q", artist.Members[0], "Freddie Mercury")
	}
}

func TestArtistEmptyMembers(t *testing.T) {
	raw := `{
        "id": 2,
        "name": "Solo Act",
        "image": "",
        "members": [],
        "creationDate": 2000,
        "firstAlbum": "01-01-2001"
    }`

	var artist Artist
	err := json.Unmarshal([]byte(raw), &artist)
	if err != nil {
		t.Fatalf("failed to parse artist: %v", err)
	}
	if len(artist.Members) != 0 {
		t.Errorf("got %d members, want 0", len(artist.Members))
	}
}

func TestArtistMalformedJSON(t *testing.T) {
	raw := `{"id": "not-a-number"}`

	var artist Artist
	err := json.Unmarshal([]byte(raw), &artist)
	if err == nil {
		t.Error("expected error for malformed JSON, got nil")
	}
}

func TestArtistsWrapperParses(t *testing.T) {
	raw := `{
        "artists": [
            {"id": 1, "name": "Queen", "image": "", "members": [], "creationDate": 1970, "firstAlbum": "14-07-1973"},
            {"id": 2, "name": "Adele", "image": "", "members": [], "creationDate": 2006, "firstAlbum": "28-01-2008"}
        ]
    }`

	var wrapper Artists
	err := json.Unmarshal([]byte(raw), &wrapper)
	if err != nil {
		t.Fatalf("failed to parse artists wrapper: %v", err)
	}
	if len(wrapper.Artists) != 2 {
		t.Errorf("got %d artists, want 2", len(wrapper.Artists))
	}
	if wrapper.Artists[0].Name != "Queen" {
		t.Errorf("got %q, want %q", wrapper.Artists[0].Name, "Queen")
	}
}
