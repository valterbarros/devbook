package controllers

import (
	"example/devbook/internal/cookies"
	"net/http"
)

func Logout(w http.ResponseWriter, r *http.Request) {
	cookies.Delete(w)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
