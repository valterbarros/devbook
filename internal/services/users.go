package services

import (
	"database/sql"
	"errors"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/models"
	"fmt"
	"net/http"
	"strings"
)

func GetUser(w http.ResponseWriter, r *http.Request, id int) (models.User, error) {
	db, err := db.Connect()

	if err != nil {
		return models.User{}, err
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	user, err := repo.UserById(id)

	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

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

func GetUserRelation(id int) (models.User, error) {
	usersCh := make(chan models.User)
	postsCh := make(chan []models.Post)
	followersCh := make(chan []models.User)
	followingCh := make(chan []models.User)

	db, err := db.Connect()

	if err != nil {
		return models.User{}, err
	}

	defer db.Close()

	go getUser(id, usersCh, db)
	go getUserPost(id, postsCh, db)
	go getFollowers(id, followersCh, db)
	go getFollowing(id, followingCh, db)

	var (
		user      models.User
		followers []models.User
		following []models.User
		posts     []models.Post
	)

	for range 4 {
		select {
		case userLoad := <-usersCh:
			if userLoad.ID == 0 {
				return models.User{}, errors.New("The user is not filled")
			}

			user = userLoad
		case followersLoad := <-followersCh:
			if followersLoad == nil {
				return models.User{}, errors.New("The followers is not filled")
			}

			followers = followersLoad
		case followingLoad := <-followingCh:
			if followingLoad == nil {
				return models.User{}, errors.New("The following is not filled")
			}

			following = followingLoad
		case postLoad := <-postsCh:
			if postLoad == nil {
				return models.User{}, errors.New("The posts is not filled")
			}

			posts = postLoad
		}
	}

	return models.User{
		Name:      user.Name,
		Nick:      user.Nick,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		ID:        user.ID,
		Followers: followers,
		Following: following,
		Posts:     posts,
	}, nil
}

func getUser(id int, ch chan models.User, db *sql.DB) {
	repo := repositories.NewRepoUsers(db)
	users, err := repo.UserById(id)

	if err != nil {
		fmt.Println("err: ", err)
		ch <- models.User{}
	}

	ch <- users
}

func getFollowers(id int, ch chan []models.User, db *sql.DB) {
	repo := repositories.NewRepoUsers(db)

	users, err := repo.Followers(id)

	if err != nil {
		fmt.Println("err: ", err)
		ch <- nil
	}

	ch <- users
}

func getFollowing(id int, ch chan []models.User, db *sql.DB) {
	repo := repositories.NewRepoUsers(db)

	users, err := repo.Following(id)

	if err != nil {
		fmt.Println("err: ", err)
		ch <- nil
	}

	ch <- users
}
