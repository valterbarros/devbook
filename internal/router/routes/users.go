package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var routeUsers = []Route{
	{
		URI:     "/users",
		Method:  http.MethodPost,
		Fn:      controllers.CreateUser,
		HasAuth: false,
	},
	{
		URI:     "/users",
		Method:  http.MethodGet,
		Fn:      controllers.GetUsers,
		HasAuth: true,
	},
	{
		URI:     "/users-search",
		Method:  http.MethodGet,
		Fn:      controllers.LoadSearchUsers,
		HasAuth: true,
	},
	{
		URI:     "/user/{userId}",
		Method:  http.MethodGet,
		Fn:      controllers.LoadUser,
		HasAuth: true,
	},
	{
		URI:     "/user-edit",
		Method:  http.MethodGet,
		Fn:      controllers.LoadEditUser,
		HasAuth: true,
	},
	{
		URI:     "/profile",
		Method:  http.MethodGet,
		Fn:      controllers.LoadProfile,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodGet,
		Fn:      controllers.GetUser,
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodPost,
		Fn:      controllers.UpdateUser,
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}",
		Method:  http.MethodDelete,
		Fn:      controllers.DeleteUser,
		HasAuth: false,
	},
	{
		URI:     "/users/{userId}/follow",
		Method:  http.MethodPost,
		Fn:      controllers.FollowUser,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/unfollow",
		Method:  http.MethodPost,
		Fn:      controllers.UnFollowUser,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/followers",
		Method:  http.MethodGet,
		Fn:      controllers.FindFollowers,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/following",
		Method:  http.MethodGet,
		Fn:      controllers.FindFollowing,
		HasAuth: true,
	},
	{
		URI:     "/update-password",
		Method:  http.MethodGet,
		Fn:      controllers.LoadUpdatePassword,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/update-password",
		Method:  http.MethodPost,
		Fn:      controllers.UpdatePassword,
		HasAuth: true,
	},
	{
		URI:     "/create-user",
		Method:  http.MethodGet,
		Fn:      controllers.LoadCreateUser,
		HasAuth: false,
	},
}
