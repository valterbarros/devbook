package routes

import (
	"example/devbook/internal/controllers/api"
	"net/http"
)

var postRoutes = []Route{
	{
		URI:     "/posts",
		Method:  http.MethodPost,
		Fn:      api.CreatePost,
		HasAuth: true,
	},
	{
		URI:     "/posts",
		Method:  http.MethodGet,
		Fn:      api.SearchPosts,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}",
		Method:  http.MethodGet,
		Fn:      api.GetPost,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}",
		Method:  http.MethodPut,
		Fn:      api.UpdatePost,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}",
		Method:  http.MethodDelete,
		Fn:      api.DeletePost,
		HasAuth: true,
	},
	{
		URI:     "/users/{userId}/posts",
		Method:  http.MethodGet,
		Fn:      api.UserPosts,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}/like",
		Method:  http.MethodPost,
		Fn:      api.LikePost,
		HasAuth: true,
	},
	{
		URI:     "/posts/{postId}/dislike",
		Method:  http.MethodPost,
		Fn:      api.DislikePost,
		HasAuth: true,
	},
}
