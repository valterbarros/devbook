package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var rotaLogin = Route{
	URI:     "/login",
	Method:  http.MethodPost,
	Fn:      controllers.Login,
	HasAuth: false,
}
