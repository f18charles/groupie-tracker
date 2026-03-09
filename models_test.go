// models/types_test.go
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

    if artist.ID != 1 {
        t.Errorf("got ID %d, want 1", artist.ID)
    }
    if artist.Name != "Queen" {
        t.Errorf("got name %q, want %q", artist.Name, "Queen")
    }
    if len(artist.Members) != 2 {
        t.Errorf("got %d members, want 2", len(artist.Members))
    }
}