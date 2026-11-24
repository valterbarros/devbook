package controllers

import (
	"example/devbook/internal/utils"
	"net/http"
)

func LoadHome(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "home.html", nil)
}
