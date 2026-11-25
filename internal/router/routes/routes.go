package routes

import (
	"example/devbook/internal/middlewares"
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
	routes = append(routes, routeLogin...)
	routes = append(routes, postRoutes...)
	routes = append(routes, homeRoute)
	routes = append(routes, routeLogout)

	for _, route := range routes {
		if route.HasAuth {
			r.HandleFunc(route.URI, middlewares.Logger(middlewares.Auth(route.Fn))).Methods(route.Method)
		} else {
			r.HandleFunc(route.URI, middlewares.Logger(route.Fn)).Methods(route.Method)
		}
	}

	fileServer := http.FileServer(http.Dir("./internal/assets"))
	r.PathPrefix("/internal/assets/").Handler(http.StripPrefix("/internal/assets/", fileServer))

	return r
}
