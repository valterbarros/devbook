package models

import "time"

type Post struct {
	ID         int       `json:"id,omitempty"`
	Title      string    `json:"title,omitempty"`
	Content    string    `json:"content,omitempty"`
	AuthorId   int       `json:"authorId,omitempty"`
	AuthorNick int       `json:"authorNick,omitempty"`
	Likes      int       `json:"likes"`
	CreatedAt  time.Time `json:"createdAt,omitempty"`
}
