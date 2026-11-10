package controllers

import (
	"encoding/json"
	"example/devbook/internal/db"
	"example/devbook/internal/repositories"
	"example/devbook/models"
	"fmt"
	"io"
	"log"
	"net/http"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("create user")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Fatal("Error create user", err)
	}

	var user models.User

	if err = json.Unmarshal(body, &user); err != nil {
		log.Fatal("Error create user", err)
	}

	db, err := db.Connect()

	if err != nil {
		log.Fatal("Error create user", err)
	}

	defer db.Close()

	repo := repositories.NewRepoUsers(db)
	id, err := repo.Create(user)

	fmt.Println("result", id)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	fmt.Fprintf(w, "Last inserted id is: %d", id)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Buscando um usuario"))
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Pegando todos os usuarios"))
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Update usuario"))
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Deletar usuario"))
}
