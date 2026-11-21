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
	SecretKey   []byte
	// It is used to auth the cookie
	HashKey []byte
	// It is used to crypto the cookie data
	BlockKey []byte
)

func Load() {
	var err error

	if err = godotenv.Load(); err != nil {
		log.Fatal("error loading envs", err)
	}

	Port, err = strconv.Atoi(os.Getenv("API_PORT"))

	HashKey = []byte(os.Getenv("HASH_KEY"))
	BlockKey = []byte(os.Getenv("BLOCK_KEY"))

	if err != nil {
		Port = 1235
	}

	StrDatabase = fmt.Sprintf("%s://%s:postgres@localhost:5432/%s?sslmode=disable", os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NOME"))
	SecretKey = []byte(os.Getenv("SECRET_KEY"))
}
