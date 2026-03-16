package routes

import (
	"groupie-tracker/internal/handlers"
	"net/http"
)

type Tree struct {
	Method string
	Path   string
}

func Routes(endPoints map[string]string) (http.Handler, []Tree) {
	mux := http.NewServeMux()
	var trees []Tree
	// Serve static files
	fs := http.FileServer(http.Dir("../internal/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	
	// Register handlers
	for endpoint, method  := range endPoints {
		mux.HandleFunc(endpoint, handlers.HomeHandler)
		if endpoint != "/" {
			endpoint = endpoint + "?id={id}"
		} else {
			endpoint = endpoint
		}
		trees = append(trees, Tree{
			Method: method,
			Path:   endpoint,
		})
	}
	
	return mux, trees
}
