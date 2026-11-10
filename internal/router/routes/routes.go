package routes

import "net/http"

type Route struct {
	URI     string
	Method  string
	Fn      func(w http.ResponseWriter, r *http.Request)
	HasAuth bool
}
