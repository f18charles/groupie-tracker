package models

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Base URL for the Groupie Trackers API
const BaseURL = "https://groupietrackers.herokuapp.com/api"

// FetchData handles the client-server request to the external API.
// It is generic, so it can fill any of your structs (Artist, Relation, etc.)
func FetchData(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("network error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error: received status %d", resp.StatusCode)
	}

	// Decoding the JSON into the target struct
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("parsing error: %v", err)
	}

	return nil
}
