package models

import (
	"errors"
	"strings"
	"time"
)

type Post struct {
	ID         int       `json:"id,omitempty"`
	Title      string    `json:"title,omitempty"`
	Content    string    `json:"content,omitempty"`
	AuthorId   int       `json:"authorId,omitempty"`
	AuthorNick string    `json:"authorNick,omitempty"`
	Likes      int       `json:"likes"`
	CreatedAt  time.Time `json:"createdAt,omitempty"`
}

func (u *Post) Prepare() error {
	u.format()

	if err := u.valid(); err != nil {
		return err
	}

	return nil
}

func (u *Post) valid() error {
	if u.Title == "" {
		return errors.New("The title is required and can't be blank")
	}

	if u.Content == "" {
		return errors.New("The content is required and can't be blank")
	}

	return nil
}

func (u *Post) format() {
	u.Title = strings.TrimSpace(u.Title)
	u.Content = strings.TrimSpace(u.Content)
}
