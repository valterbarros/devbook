package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var routeLogout = Route{
	URI:     "/logout",
	Method:  http.MethodGet,
	Fn:      controllers.Logout,
	HasAuth: true,
}
