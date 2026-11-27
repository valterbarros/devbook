package services

import (
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/models"
	"net/http"
	"strings"
)

func GetUsers(w http.ResponseWriter, r *http.Request) ([]models.User, error) {
	nameOrNick := strings.ToLower(r.URL.Query().Get("user"))

	db, err := db.Connect()

	if err != nil {
		return nil, err
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	users, err := repo.Search(nameOrNick)

	if err != nil {
		return nil, err
	}

	return users, nil
}
