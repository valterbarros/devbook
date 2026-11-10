package main

import (
	"example/devbook/internal/router"
	"log"
	"net/http"
)

func main() {
	r := router.Generate()

	log.Fatal(http.ListenAndServe(":1235", r))
}
