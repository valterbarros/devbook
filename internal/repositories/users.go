package repositories

import (
	"database/sql"
	"example/devbook/models"
	"fmt"
)

type users struct {
	db *sql.DB
}

func NewRepoUsers(db *sql.DB) *users {
	return &users{db}
}

func (u users) Create(user models.User) (int64, error) {
	var id int
	err := u.db.QueryRow("insert into users (name, nick, email, password) values ($1, $2, $3, $4) returning id", user.Name, user.Nick, user.Email, user.Password).Scan(&id)

	if err != nil {
		return 0, err
	}

	fmt.Println("lastInsert", id)

	return int64(id), nil
}
