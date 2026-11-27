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

func (u users) Search(nameOrNick string) ([]models.User, error) {
	nameOrNick = fmt.Sprintf("%%%s%%", nameOrNick)
	fmt.Println("Hey man", "hey", nameOrNick)
	lines, err := u.db.Query("select id, name, nick, email, createdAt from users where name LIKE $1 or nick LIKE $2", nameOrNick, nameOrNick)
	if err != nil {
		return nil, err
	}
	defer lines.Close()

	users := []models.User{}

	for lines.Next() {
		user := models.User{}

		if err = lines.Scan(
			&user.ID,
			&user.Name,
			&user.Nick,
			&user.Email,
			&user.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := lines.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (u users) UserById(id int) (models.User, error) {
	lines, err := u.db.Query("select id, name, nick, email, createdAt from users where id = $1", id)

	if err != nil {
		return models.User{}, err
	}
	defer lines.Close()

	user := models.User{}

	if lines.Next() {
		if err = lines.Scan(
			&user.ID,
			&user.Name,
			&user.Nick,
			&user.Email,
			&user.CreatedAt,
		); err != nil {
			return models.User{}, err
		}
	}

	return user, nil
}

func (u users) Update(id int, user models.User) error {
	_, err := u.db.Exec("update users set name = $1, nick = $2, email = $3 where id = $4", user.Name, user.Nick, user.Email, id)

	if err != nil {
		return err
	}

	return nil
}

func (u users) UpdatePassword(id int, password string) error {
	_, err := u.db.Exec("update users set password = $1 where id = $2", password, id)

	if err != nil {
		return err
	}

	return nil
}

func (u users) Delete(id int) error {
	_, err := u.db.Exec("delete from users where id = $1", id)

	if err != nil {
		return err
	}

	return nil
}

func (u users) UserByEmail(email string) (models.User, error) {
	lines, err := u.db.Query("select id, password from users where email = $1", email)

	if err != nil {
		return models.User{}, err
	}
	defer lines.Close()

	user := models.User{}

	if lines.Next() {
		if err = lines.Scan(
			&user.ID,
			&user.Password,
		); err != nil {
			return models.User{}, err
		}
	}

	return user, nil
}

func (u users) Follow(userId, followId int) error {
	_, err := u.db.Exec("insert into followers (user_id, follower_id) values ($1, $2) ON CONFLICT DO NOTHING;", userId, followId)

	if err != nil {
		return err
	}

	return nil
}

func (u users) UnFollow(userId, followId int) error {
	_, err := u.db.Exec("delete from followers where user_id = $1 and follower_id = $2;", userId, followId)

	if err != nil {
		return err
	}

	return nil
}

func (u users) Followers(id int) ([]models.User, error) {
	lines, err := u.db.Query(`
		select u.id, u.name, u.nick, u.email, u.createdAt from users u
		join followers s on u.id = s.follower_id
		where s.user_id = $1`, id)

	if err != nil {
		return nil, err
	}

	defer lines.Close()

	users := []models.User{}

	for lines.Next() {
		user := models.User{}

		if err = lines.Scan(
			&user.ID,
			&user.Name,
			&user.Nick,
			&user.Email,
			&user.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := lines.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (u users) Following(id int) ([]models.User, error) {
	lines, err := u.db.Query(`
		select u.id, u.name, u.nick, u.email, u.createdAt from users u
		join followers s on u.id = s.user_id
		where s.follower_id = $1`, id)

	if err != nil {
		return nil, err
	}

	defer lines.Close()

	users := []models.User{}

	for lines.Next() {
		user := models.User{}

		if err = lines.Scan(
			&user.ID,
			&user.Name,
			&user.Nick,
			&user.Email,
			&user.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := lines.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (u users) GetPassword(id int) (string, error) {
	line := u.db.QueryRow("select password from users where id = $1", id)

	user := models.User{}

	if err := line.Scan(&user.Password); err != nil {
		return "", err
	}

	return user.Password, nil
}
