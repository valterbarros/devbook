package services

import (
	"example/devbook/internal/auth"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/models"
	"net/http"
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
