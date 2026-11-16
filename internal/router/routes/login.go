package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var routeLogin = Route{
	URI:     "/login",
	Method:  http.MethodPost,
	Fn:      controllers.Login,
	HasAuth: false,
}
