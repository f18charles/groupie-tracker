package main

import (
	"groupie-tracker/internal/handlers"
	"net/http"
)

func setupRouter() http.Handler {
	mux := http.NewServeMux()
	//static
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// web handlers
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/artist", handlers.ArtistHandler)
	return mux
}

func main() {
	r := setupRouter()
	http.ListenAndServe(":8080", r)
}
