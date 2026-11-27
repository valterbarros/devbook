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

func (u Posts) PostById(id int) (models.Post, error) {
	lines, err := u.db.Query(`
		select p.id, COALESCE(p.likes, 0) AS likes, p.title, p.content, p.author_id, p.createdat, u.nick from posts p
		inner join users u on u.id = p.author_id
		where p.id = $1
	`, id)

	if err != nil {
		return models.Post{}, err
	}
	defer lines.Close()

	post := models.Post{}

	if lines.Next() {
		if err = lines.Scan(
			&post.ID,
			&post.Likes,
			&post.Title,
			&post.Content,
			&post.AuthorId,
			&post.CreatedAt,
			&post.AuthorNick,
		); err != nil {
			return models.Post{}, err
		}
	}

	return post, nil
}

func (u Posts) GetPosts(id int) ([]models.Post, error) {
	lines, err := u.db.Query(`
		select distinct p.id, COALESCE(p.likes, 0) AS likes, p.title, p.content, p.author_id, p.createdat, u.nick from posts p
		inner join users u on u.id = p.author_id
		left join followers f on f.user_id = p.author_id
		where u.id = $1 or f.follower_id = $2
		order by 1 desc
	`, id, id)
	if err != nil {
		return nil, err
	}
	defer lines.Close()

	posts := []models.Post{}

	for lines.Next() {
		post := models.Post{}

		if err = lines.Scan(
			&post.ID,
			&post.Likes,
			&post.Title,
			&post.Content,
			&post.AuthorId,
			&post.CreatedAt,
			&post.AuthorNick,
		); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := lines.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func (u Posts) Update(id int, post models.Post) error {
	_, err := u.db.Exec("update posts set title = $1, content = $2 where id = $3", post.Title, post.Content, id)

	if err != nil {
		return err
	}

	return nil
}

func (u Posts) Delete(id int) error {
	_, err := u.db.Exec("delete from posts where id = $1", id)

	if err != nil {
		return err
	}

	return nil
}

func (u Posts) GetByUser(id int) ([]models.Post, error) {
	lines, err := u.db.Query(`
		select distinct p.id, COALESCE(p.likes, 0) AS likes, p.title, p.content, p.author_id, p.createdat, u.nick from posts p
		inner join users u on u.id = p.author_id
		where p.author_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer lines.Close()

	posts := []models.Post{}

	for lines.Next() {
		post := models.Post{}

		if err = lines.Scan(
			&post.ID,
			&post.Likes,
			&post.Title,
			&post.Content,
			&post.AuthorId,
			&post.CreatedAt,
			&post.AuthorNick,
		); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := lines.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func (u Posts) Like(id int) error {
	_, err := u.db.Exec("update posts set likes = coalesce(likes, 0) + 1 where id = $1", id)

	if err != nil {
		return err
	}

	return nil
}

func (u Posts) DisLike(id int) error {
	_, err := u.db.Exec(`
	update posts set likes =
	CASE
		WHEN likes > 0 THEN likes - 1
		ELSE 0
	END
	where id = $1
	`, id)

	if err != nil {
		return err
	}

	return nil
}
