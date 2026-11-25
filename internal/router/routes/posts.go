package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var postRoutes = []Route{
	{
		URI:     "/posts/{postId}/edit",
		Method:  http.MethodGet,
		Fn:      controllers.LoadPostEdit,
		HasAuth: true,
	},
	{
		URI:     "/posts",
		Method:  http.MethodPost,
		Fn:      controllers.CreatePost,
		HasAuth: true,
	},
	{
		URI:     "/posts",
		Method:  http.MethodGet,
		Fn:      controllers.SearchPosts,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}",
		Method:  http.MethodGet,
		Fn:      controllers.GetPost,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}",
		Method:  http.MethodPost,
		Fn:      controllers.UpdatePost,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}",
		Method:  http.MethodDelete,
		Fn:      controllers.DeletePost,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/posts",
		Method:  http.MethodGet,
		Fn:      controllers.UserPosts,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}/like",
		Method:  http.MethodPost,
		Fn:      controllers.LikePost,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}/unlike",
		Method:  http.MethodPost,
		Fn:      controllers.UnlikePost,
		HasAuth: true,
	},
}
