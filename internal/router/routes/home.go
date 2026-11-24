package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var homeRoute = Route{
	URI:     "/home",
	Method:  http.MethodGet,
	Fn:      controllers.LoadHome,
	HasAuth: true,
}
