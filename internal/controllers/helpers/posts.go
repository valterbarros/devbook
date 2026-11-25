package helpers

import (
	"example/devbook/internal/services"
	"example/devbook/internal/utils"
	"example/devbook/models"
	"net/http"
)

type PostEditPage struct {
	Form  models.Post
	Error error
}

func NewPostEditPage(form models.Post, err error) *PostEditPage {
	return &PostEditPage{Form: form, Error: err}
}

func RenderPostEdit(w http.ResponseWriter, r *http.Request, postEdit *PostEditPage) error {
	post, err := services.GetPost(w, r)

	if err != nil {
		return err
	}

	postEdit.Form.Content = post.Content
	postEdit.Form.Title = post.Title
	postEdit.Form.ID = post.ID

	utils.ExecuteTemplate(w, "update-post.html", postEdit)

	return nil
}
