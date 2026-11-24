package controllers

import (
	"encoding/json"
	"example/devbook/internal/auth"
	"example/devbook/internal/cookies"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/internal/responses"
	"example/devbook/internal/security"
	"example/devbook/internal/utils"
	"example/devbook/models"
	"io"
	"net/http"
	"strconv"
)

func LoadLogin(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "login.html", nil)
}

func Login(w http.ResponseWriter, r *http.Request) {
	// TODO: convert it to use ParseForm
	// err := r.ParseForm()
	// fmt.Println("body", r.PostForm, err)
	body, err := io.ReadAll(r.Body)

	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var user models.User
	if err = json.Unmarshal(body, &user); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
	}

	db, err := db.Connect()

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	usr, err := repo.UserByEmail(user.Email)

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	if err = security.CheckPass(usr.Password, user.Password); err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	token, err := auth.CreateToken(usr.ID)
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	if err = cookies.Save(w, strconv.Itoa(usr.ID), token); err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]any{"id": usr.ID, "token": token})
}
