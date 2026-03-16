package routes

import (
	"groupie-tracker/internal/handlers"
	"net/http"
)

type Tree struct {
	Method string
	Path   string
}

func NewTree(method, path string) *Tree {
	return &Tree{
		Method: method,
		Path:   path,
	}
}

func Routes() (http.Handler, []Tree) {
	mux := http.NewServeMux()
	var trees []Tree
	// Serve static files
	fs := http.FileServer(http.Dir("../internal/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Register handlers
	mux.HandleFunc("/", handlers.HomeHandler)
	trees = append(trees, Tree{
		Method: http.MethodGet,
		Path:   "/",
	})
	mux.HandleFunc("/artist", handlers.ArtistHandler)
	trees = append(trees, Tree{
		Method: http.MethodGet,
		Path:   "/artist?id={id}",
	})

	return mux, trees
}
