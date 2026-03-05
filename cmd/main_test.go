package main

import (
	"groupie-tracker/internal/handlers"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
)

func init() {
	tmpl := template.Must(template.New("index.html").Parse(`<html>{{range .}}{{.ID}}{{end}}</html>`))
	template.Must(tmpl.New("artist.html").Parse(`<html>{{.ID}}</html>`))
	handlers.SetTemplateCache(tmpl)
}

func TestHomeRoute(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler := setupRouter()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200 got %d", rec.Code)
	}
}

func TestArtistRouteValid(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/artist?id=1", nil)
	rec := httptest.NewRecorder()

	handler := setupRouter()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200 got %d", rec.Code)
	}

}

func TestArtistRouteInvalidID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/artist/abc", nil)
	rec := httptest.NewRecorder()

	handler := setupRouter()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
		t.Errorf("expected 400 or 404 got %d", rec.Code)
	}

}
