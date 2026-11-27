package controllers

import (
	"errors"
	"example/devbook/internal/auth"
	"example/devbook/internal/cookies"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/internal/responses"
	"example/devbook/internal/security"
	"example/devbook/internal/services"
	"example/devbook/internal/utils"
	"example/devbook/models"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

func LoadCreateUser(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "create-user.html", nil)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var user models.User

	user.Name = r.FormValue("name")
	user.Email = r.FormValue("email")
	user.Nick = r.FormValue("nick")
	user.Password = r.FormValue("password")

	if err = user.Prepare("newUser"); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	id, err := repo.Create(user)
	user.ID = int(id)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	http.Redirect(w, r, "/home", http.StatusMovedPermanently)
}

func LoadUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["userId"])
	user, err := services.GetUserRelation(id)

	if err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	cookie, _ := cookies.Read(r)
	loggedUser, _ := strconv.Atoi(cookie["id"])

	if id == loggedUser {
		http.Redirect(w, r, "/profile", 302)
		return
	}

	utils.ExecuteTemplate(w, "user.html", map[string]any{
		"User":       user,
		"LoggedUser": loggedUser,
	})
}

func LoadProfile(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)
	loggedUser, _ := strconv.Atoi(cookie["id"])
	user, err := services.GetUserRelation(loggedUser)

	if err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	utils.ExecuteTemplate(w, "profile.html", user)
}

// TODO: move db code to service
func LoadEditUser(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)
	loggedUser, _ := strconv.Atoi(cookie["id"])

	user, err := services.GetUser(w, r, loggedUser)
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	utils.ExecuteTemplate(w, "edit-user.html", user)
}

func LoadUpdatePassword(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)
	loggedUser, _ := strconv.Atoi(cookie["id"])

	utils.ExecuteTemplate(w, "update-password.html", map[string]any{
		"Id":    loggedUser,
		"Error": nil,
	})
}

// TODO: remove or reuse service
func GetUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	if err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	users, err := repo.UserById(id)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, 200, users)
}

func LoadSearchUsers(w http.ResponseWriter, r *http.Request) {
	users, err := services.GetUsers(w, r)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	utils.ExecuteTemplate(w, "users.html", users)
}

// TODO: Remove it or user service
func GetUsers(w http.ResponseWriter, r *http.Request) {
	nameOrNick := strings.ToLower(r.URL.Query().Get("user"))

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	users, err := repo.Search(nameOrNick)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, 200, users)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	userIdToken, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	if userIdToken != id {
		responses.Err(w, http.StatusForbidden, errors.New("It is not possible to run that"))
		return
	}

	err = r.ParseForm()
	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var user models.User

	user.Name = r.FormValue("name")
	user.Email = r.FormValue("email")
	user.Nick = r.FormValue("nick")
	user.Password = r.FormValue("password")

	if err = user.Prepare("update"); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	err = repo.Update(id, user)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	userIdToken, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	if userIdToken != id {
		responses.Err(w, http.StatusForbidden, errors.New("It is not possible to run that"))
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	err = repo.Delete(id)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	cookies.Delete(w)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func FollowUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	followId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	if id == followId {
		responses.Err(w, http.StatusForbidden, errors.New("Its not possible to follow youself"))
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)

	if err = repo.Follow(id, followId); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}

func UnFollowUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	followId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	if id == followId {
		responses.Err(w, http.StatusForbidden, errors.New("not possible do that"))
		return
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)

	if err = repo.UnFollow(id, followId); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}

func FindFollowers(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)

	followers, err := repo.Followers(id)

	fmt.Println("followers: ", followers)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusOK, followers)
}

func FindFollowing(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)

	following, err := repo.Following(id)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusOK, following)
}

func UpdatePassword(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["userId"])

	followId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	if id != followId {
		responses.Err(w, http.StatusForbidden, errors.New("not possible to update password from other user"))
		return
	}

	err = r.ParseForm()
	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	if r.FormValue("new-password") != r.FormValue("confirm-password") {
		utils.ExecuteTemplate(w, "update-password.html", map[string]any{
			"Id":    followId,
			"Error": "The new password confirmation dont match",
		})

		return
	}

	var password models.Password
	password.Actual = r.FormValue("password")
	password.New = r.FormValue("new-password")

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)

	actualPassword, err := repo.GetPassword(id)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	if err = security.CheckPass(actualPassword, password.Actual); err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	passWithHash, err := security.Hash(password.New)
	if err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	if err = repo.UpdatePassword(id, string(passWithHash)); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}
