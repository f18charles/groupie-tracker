package main

import (
	"strings"
    "net/http"
    "net/http/httptest"
    "testing"
    "groupie-tracker/internal/handlers"
    // "groupie-tracker/internal/testutils"
)

func TestFullStackIntegration(t *testing.T) {
    // Team Member 1 sets up mock API
    mockAPI := testutils.MockServer(t, map[string]http.HandlerFunc{
        "/api/artists": func(w http.ResponseWriter, r *http.Request) {
            w.WriteHeader(http.StatusOK)
            w.Write([]byte(`[{"id":1,"name":"Queen","members":["Freddie"],"creationDate":1970}]`))
        },
    })
    defer mockAPI.Close()

    // Override API URL
    originalBaseURL := handlers.baseURL
    handlers.BaseURL = mockAPI.URL + "/api"
    defer func() { handlers.BaseURL = originalBaseURL }()

    // Team Member 2 sets up server
    req := httptest.NewRequest("GET", "/", nil)
    rr := httptest.NewRecorder()
    
    handlers.HomeHandler(rr, req)

    // Team Member 3 verifies output
    if rr.Code != http.StatusOK {
        t.Errorf("Integration test failed: status %d", rr.Code)
    }

    // Check that HTML contains expected content
    body := rr.Body.String()
    if !strings.Contains(body, "Queen") {
        t.Error("Integration test failed: Expected artist name not found in response")
    }
}