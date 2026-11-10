package routes

import (
	"net/http"

	"github.com/gorilla/mux"
)

type Route struct {
	URI     string
	Method  string
	Fn      func(w http.ResponseWriter, r *http.Request)
	HasAuth bool
}

func Configure(r *mux.Router) *mux.Router {
	for _, route := range routeUsers {
		r.HandleFunc(route.URI, route.Fn).Methods(route.Method)
	}

	return r
}
