package controllers

import "net/http"

func CreateUser(w http.ResponseWriter, r *http.Response) {
	w.Write([]byte("Criando usuario"))
}

func GetUser(w http.ResponseWriter, r *http.Response) {
	w.Write([]byte("Buscando um usuario"))
}

func GetUsers(w http.ResponseWriter, r *http.Response) {
	w.Write([]byte("Pegando todos os usuarios"))
}

func UpdateUser(w http.ResponseWriter, r *http.Response) {
	w.Write([]byte("Update usuario"))
}

func DeleteUser(w http.ResponseWriter, r *http.Response) {
	w.Write([]byte("Deletar usuario"))
}
