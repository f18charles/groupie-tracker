package routes

import (
	"net/http"
)

type Tree struct {
	Handler http.HandlerFunc
	Method  string
	Path    string
}

func Routes(trees []Tree) (http.Handler) {
	mux := http.NewServeMux()
	// Serve static files
	fs := http.FileServer(http.Dir("../internal/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Register handlers
	for _, i := range trees {
		mux.HandleFunc(i.Path, i.Handler)
	}
	
	return mux
}
