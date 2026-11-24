package controllers

import (
	"example/devbook/internal/cookies"
	"example/devbook/internal/responses"
	"example/devbook/internal/services"
	"example/devbook/internal/utils"
	"net/http"
	"strconv"
)

func LoadHome(w http.ResponseWriter, r *http.Request) {
	posts, err := services.SearchPosts(w, r)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	cookie, _ := cookies.Read(r)

	userId, _ := strconv.Atoi(cookie["id"])

	utils.ExecuteTemplate(w, "home.html", map[string]any{
		"Posts":  posts,
		"UserId": userId,
	})
}
