package routes

import (
	"example/devbook/internal/controllers/api"
	"example/devbook/internal/controllers/web"
	"net/http"
)

var routeUsers = []Route{
	{
		URI:     "/users",
		Method:  http.MethodPost,
		Fn:      api.CreateUser,
		HasAuth: false,
	},
	{
		URI:     "/users",
		Method:  http.MethodGet,
		Fn:      api.GetUsers,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodGet,
		Fn:      api.GetUser,
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodPut,
		Fn:      api.UpdateUser,
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodDelete,
		Fn:      api.DeleteUser,
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}/follow",
		Method:  http.MethodPost,
		Fn:      api.FollowUser,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/unfollow",
		Method:  http.MethodPost,
		Fn:      api.UnFollowUser,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/followers",
		Method:  http.MethodGet,
		Fn:      api.FindFollowers,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/following",
		Method:  http.MethodGet,
		Fn:      api.FindFollowing,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/update-password",
		Method:  http.MethodPost,
		Fn:      api.UpdatePassword,
		HasAuth: true,
	},
	{
		URI:     "/create-user",
		Method:  http.MethodGet,
		Fn:      web.LoadCreateUser,
		HasAuth: false,
	},
}
