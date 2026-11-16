package controllers

import (
	"encoding/json"
	"example/devbook/internal/auth"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/internal/responses"
	"example/devbook/models"
	"io"
	"net/http"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	userId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var post models.Post

	if err = json.Unmarshal(body, &post); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	post.AuthorId = userId

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	post.ID, err = repo.Create(post)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, 200, post)
}

func SearchPosts(w http.ResponseWriter, r *http.Request) {}
func GetPost(w http.ResponseWriter, r *http.Request)     {}
func UpdatePost(w http.ResponseWriter, r *http.Request)  {}
func DeletePost(w http.ResponseWriter, r *http.Request)  {}
