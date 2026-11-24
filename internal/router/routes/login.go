package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var routeLogin = []Route{
	{
		URI:     "/login",
		Method:  http.MethodPost,
		Fn:      controllers.Login,
		HasAuth: false,
	},
	{
		URI:     "/",
		Method:  http.MethodGet,
		Fn:      controllers.LoadLogin,
		HasAuth: false,
	},
	{
		URI:     "/login",
		Method:  http.MethodGet,
		Fn:      controllers.LoadLogin,
		HasAuth: false,
	},
}
