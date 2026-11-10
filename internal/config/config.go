package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	StrDatabase = ""
	Port        = 0
)

func Load() {
	var err error

	if err = godotenv.Load(); err != nil {
		log.Fatal("error loading envs", err)
	}

	Port, err = strconv.Atoi(os.Getenv("API_PORT"))

	if err != nil {
		Port = 1235
	}

	// postgres://postgres:postgres@localhost:5432/godb?sslmode=disable
	StrDatabase = fmt.Sprintf("%s://%s:postgres@localhost:5432/%s?sslmode=disable", os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NOME"))
}
