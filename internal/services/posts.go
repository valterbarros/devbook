package services

import (
	"example/devbook/internal/auth"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/models"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func SearchPosts(w http.ResponseWriter, r *http.Request) ([]models.Post, error) {
	userIdToken, err := auth.ExtractUserId(r)
	if err != nil {
		return nil, err
	}

	db, err := db.Connect()

	if err != nil {
		return nil, err
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	posts, err := repo.GetPosts(userIdToken)

	if err != nil {
		return nil, err
	}

	return posts, nil
}

func GetPost(w http.ResponseWriter, r *http.Request) (models.Post, error) {
	parametros := mux.Vars(r)
	postId, err := strconv.ParseUint(parametros["postId"], 10, 64)
	if err != nil {
		return models.Post{}, err
	}

	db, err := db.Connect()

	if err != nil {
		return models.Post{}, err
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	post, err := repo.PostById(int(postId))

	if err != nil {
		return models.Post{}, err
	}

	return post, nil
}
