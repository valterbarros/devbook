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
	routes := routeUsers
	routes = append(routes, rotaLogin)

	for _, route := range routes {
		r.HandleFunc(route.URI, route.Fn).Methods(route.Method)
	}

	return r
}
