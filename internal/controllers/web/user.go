package web

import (
	"example/devbook/internal/utils"
	"net/http"
)

func LoadCreateUser(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "create-user.html", nil)
}
