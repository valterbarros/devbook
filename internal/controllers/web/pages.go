package web

import (
	"example/devbook/internal/utils"
	"net/http"
)

func LoadLogin(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "login.html", nil)
}

func LoadCreateUser(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "create-user.html", nil)
}

func LoadHome(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "home.html", nil)
}
