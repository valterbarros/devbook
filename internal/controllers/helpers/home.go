package helpers

import (
	"example/devbook/internal/cookies"
	"example/devbook/internal/services"
	"example/devbook/internal/utils"
	"example/devbook/models"
	"net/http"
	"strconv"
)

type HomePage struct {
	Posts  []models.Post
	UserId int
	Form   models.Post
	Error  error
}

func NewHomePage(form models.Post, err error) *HomePage {
	return &HomePage{Form: form, Error: err}
}

func RenderHome(w http.ResponseWriter, r *http.Request, hp *HomePage) error {
	posts, err := services.SearchPosts(w, r)

	if err != nil {
		return err
	}

	cookie, _ := cookies.Read(r)

	userId, _ := strconv.Atoi(cookie["id"])

	hp.Posts = posts
	hp.UserId = userId

	utils.ExecuteTemplate(w, "home.html", hp)

	return nil
}
