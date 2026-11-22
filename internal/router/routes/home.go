package routes

import (
	"example/devbook/internal/controllers/web"
	"net/http"
)

var homeRoute = Route{
	URI:     "/home",
	Method:  http.MethodGet,
	Fn:      web.LoadHome,
	HasAuth: true,
}
