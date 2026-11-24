package routes

import (
	"example/devbook/internal/controllers"
	"net/http"
)

var postRoutes = []Route{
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
		Method:  http.MethodPut,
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
		URI:     "/posts/{postId}/dislike",
		Method:  http.MethodPost,
		Fn:      controllers.DislikePost,
		HasAuth: true,
	},
}
