package controllers

import (
	"example/devbook/internal/auth"
	"example/devbook/internal/cookies"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/internal/responses"
	"example/devbook/internal/security"
	"example/devbook/internal/utils"
	"example/devbook/models"
	"net/http"
	"strconv"
)

func LoadLogin(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)

	if cookie["token"] != "" {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	utils.ExecuteTemplate(w, "login.html", nil)
}

func Login(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()

	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var user models.User
	user.Email = r.FormValue("email")
	user.Password = r.FormValue("password")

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

	http.Redirect(w, r, "/home", http.StatusMovedPermanently)
}
