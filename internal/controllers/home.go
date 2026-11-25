package controllers

import (
	"example/devbook/internal/controllers/helpers"
	"example/devbook/internal/responses"
	"net/http"
)

func LoadHome(w http.ResponseWriter, r *http.Request) {
	err := helpers.RenderHome(w, r, &helpers.HomePage{})

	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
}
