package routes

import "net/http"

var routeUsers = []Route{
	{
		URI:     "/users",
		Method:  http.MethodPost,
		Fn:      func(w http.ResponseWriter, r *http.Request) {},
		HasAuth: false,
	},
	{
		URI:     "/users",
		Method:  http.MethodGet,
		Fn:      func(w http.ResponseWriter, r *http.Request) {},
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodGet,
		Fn:      func(w http.ResponseWriter, r *http.Request) {},
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodPut,
		Fn:      func(w http.ResponseWriter, r *http.Request) {},
		HasAuth: false,
	},
}
