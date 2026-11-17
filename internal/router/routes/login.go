package routes

import (
	"example/devbook/internal/controllers/api"
	"example/devbook/internal/controllers/web"
	"net/http"
)

var routeLogin = []Route{
	{
		URI:     "/login",
		Method:  http.MethodPost,
		Fn:      api.Login,
		HasAuth: false,
	},
	{
		URI:     "/",
		Method:  http.MethodGet,
		Fn:      web.LoadLogin,
		HasAuth: false,
	},
	{
		URI:     "/login",
		Method:  http.MethodGet,
		Fn:      web.LoadLogin,
		HasAuth: false,
	},
}
