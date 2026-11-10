package repositories

import (
	"database/sql"
	"example/devbook/models"
	"fmt"
	"time"
)

type users struct {
	db *sql.DB
}

// type fala interface {
// 	open(name string) string
// }

func NewRepoUsers(db *sql.DB) *users {
	return &users{db}
}

func (u users) Create(user models.User) (int64, error) {
	var id int
	err := u.db.QueryRow("insert into users (name, nick, email, password, createdAt) values ($1, $2, $3, $4, $5) returning id", user.Name, user.Nick, user.Email, user.Password, time.Now()).Scan(&id)

	if err != nil {
		return 0, err
	}

	if err != nil {
		return 0, err
	}

	fmt.Println("lastInsert", id)

	return int64(id), nil
}
