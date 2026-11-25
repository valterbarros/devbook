package controllers

import (
	"errors"
	"example/devbook/internal/auth"
	"example/devbook/internal/controllers/helpers"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/internal/responses"
	"example/devbook/models"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	userId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	err = r.ParseForm()

	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var post models.Post

	post.Title = r.FormValue("title")
	post.Content = r.FormValue("content")
	post.AuthorId = userId

	if err = post.Prepare(); err != nil {
		err = helpers.RenderHome(w, r, helpers.NewHomePage(post, err))
		if err != nil {
			responses.Err(w, http.StatusInternalServerError, err)
			return
		}

		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	post.ID, err = repo.Create(post)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

// TODO: remove or reuse service
func SearchPosts(w http.ResponseWriter, r *http.Request) {
	userIdToken, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	posts, err := repo.GetPosts(userIdToken)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusOK, posts)
}

// TODO: remove or reuse service
func GetPost(w http.ResponseWriter, r *http.Request) {
	parametros := mux.Vars(r)
	postId, erro := strconv.ParseUint(parametros["postId"], 10, 64)
	if erro != nil {
		responses.Err(w, http.StatusBadRequest, erro)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	post, err := repo.PostById(int(postId))

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, 200, post)
}

func LoadPostEdit(w http.ResponseWriter, r *http.Request) {
	err := helpers.RenderPostEdit(w, r, helpers.NewPostEditPage(models.Post{}, nil))

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
}

func UpdatePost(w http.ResponseWriter, r *http.Request) {
	userId, erro := auth.ExtractUserId(r)
	if erro != nil {
		responses.Err(w, http.StatusUnauthorized, erro)
		return
	}

	params := mux.Vars(r)
	postId, erro := strconv.Atoi(params["postId"])
	if erro != nil {
		responses.Err(w, http.StatusBadRequest, erro)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	postSaved, err := repo.PostById(postId)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	if postSaved.AuthorId != userId {
		responses.Err(w, http.StatusInternalServerError, errors.New("It is not possible to update"))
		return
	}

	err = r.ParseForm()

	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var post models.Post

	post.Title = r.FormValue("title")
	post.Content = r.FormValue("content")

	if err = post.Prepare(); err != nil {
		err := helpers.RenderPostEdit(w, r, helpers.NewPostEditPage(post, err))

		if err != nil {
			responses.Err(w, http.StatusInternalServerError, err)
			return
		}

		return
	}

	if err = repo.Update(postId, post); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	userId, erro := auth.ExtractUserId(r)
	if erro != nil {
		responses.Err(w, http.StatusUnauthorized, erro)
		return
	}

	parametros := mux.Vars(r)
	postId, erro := strconv.Atoi(parametros["postId"])
	if erro != nil {
		responses.Err(w, http.StatusBadRequest, erro)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	postSaved, err := repo.PostById(postId)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	if postSaved.AuthorId != userId {
		responses.Err(w, http.StatusInternalServerError, errors.New("It is not possible to update"))
		return
	}

	if err = repo.Delete(postId); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}

func UserPosts(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, erro := strconv.Atoi(params["userId"])
	if erro != nil {
		responses.Err(w, http.StatusBadRequest, erro)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	posts, err := repo.GetByUser(userId)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusOK, posts)
}

func LikePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, erro := strconv.Atoi(params["postId"])
	if erro != nil {
		responses.Err(w, http.StatusBadRequest, erro)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	err = repo.Like(postId)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}

func UnlikePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, erro := strconv.Atoi(params["postId"])
	if erro != nil {
		responses.Err(w, http.StatusBadRequest, erro)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoPosts(db)
	err = repo.DisLike(postId)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}
