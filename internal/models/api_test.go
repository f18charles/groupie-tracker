package models

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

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
