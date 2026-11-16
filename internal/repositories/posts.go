package repositories

import (
	"database/sql"
	"example/devbook/models"
)

type Posts struct {
	db *sql.DB
}

func NewRepoPosts(db *sql.DB) *Posts {
	return &Posts{db}
}

func (p Posts) Create(post models.Post) (int, error) {
	var id int
	err := p.db.QueryRow("insert into posts (title, content, author_id) values ($1, $2, $3) returning id", post.Title, post.Content, post.AuthorId).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}
