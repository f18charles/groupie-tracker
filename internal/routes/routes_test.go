package routes

import (
	"net/http"
	"reflect"
	"testing"
)

func TestRoutes(t *testing.T) {
	endpoints := map[string]string {
		"/":http.MethodGet,
		"/source":http.MethodGet,
	}
	var testTree []Tree
	testMux := http.NewServeMux()
	testMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {})
	testTree = append(testTree, Tree{
		Method: http.MethodGet,
		Path: "/",
	})
	testMux.HandleFunc("/source", func(w http.ResponseWriter, r *http.Request) {})
	testTree = append(testTree, Tree{
		Method: http.MethodGet,
		Path: "/source?id={id}",
	})
	test_mux := http.Handler(testMux)

	mux, routes := Routes(endpoints)

	if !(reflect.DeepEqual(test_mux, mux)) {
		t.Errorf("the routes aren't made properly\n")
	}
	if !reflect.DeepEqual(testTree, routes) {
		t.Errorf("the routes arent displayed properly\n")
	}
}