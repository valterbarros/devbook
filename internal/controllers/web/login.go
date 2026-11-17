package web

import (
	"example/devbook/internal/utils"
	"net/http"
)

func LoadLogin(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "login.html", nil)
}
